package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
)

const (
	clipsPath   = "eval/clips.csv"
	resultsPath = "eval/results.json"
)

// clip is one row of clips.csv: what a person saw, written down before the model watched it.
type clip struct {
	videoURL     string
	content      string
	liftVisible  bool
	spotterTouch string
	split        string
	truth        Claim // WeightKg is 0 when unknown
}

// evalResult is saved per clip, so new flag rules can be scored without calling Gemini again.
type evalResult struct {
	Observation Observation `json:"observation"`
	Unrelated   bool        `json:"unrelated"`
}

type score struct{ truePositive, falsePositive, falseNegative, cases int }

// runEval scores one split of clips.csv: go run . eval tune|test
func runEval(ctx context.Context, args []string) error {
	if len(args) != 1 || (args[0] != "tune" && args[0] != "test") {
		return errors.New("usage: go run . eval tune|test")
	}
	gemini, err := geminiFromEnv()
	if err != nil {
		return err
	}
	clips, err := readClips(clipsPath)
	if err != nil {
		return err
	}
	clips = slices.DeleteFunc(clips, func(c clip) bool { return c.split != args[0] })
	results := map[string]evalResult{}
	if data, err := os.ReadFile(resultsPath); err == nil {
		if err := json.Unmarshal(data, &results); err != nil {
			return fmt.Errorf("%s: %w", resultsPath, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	scores := map[string]*score{}
	for i, c := range clips {
		key := gemini.model + " " + promptVersion + " " + c.videoURL
		result, saved := results[key]
		if !saved {
			fmt.Printf("%d/%d %s\n", i+1, len(clips), c.videoURL)
			result.Observation, result.Unrelated, err = gemini.Screen(ctx, c.videoURL)
			if err != nil {
				return fmt.Errorf("finished clips are saved, run again to continue: %w", err)
			}
			results[key] = result
			data, err := json.MarshalIndent(results, "", "  ")
			if err != nil {
				return err
			}
			if err := os.WriteFile(resultsPath, data, 0o644); err != nil {
				return err
			}
		}
		scoreClip(c, result, scores)
	}

	fmt.Printf("\n%s, prompt %s, %d clips (%s)\n", gemini.model, promptVersion, len(clips), args[0])
	fmt.Printf("%-18s %6s %10s %8s %12s\n", "flag", "cases", "precision", "recall", "false alarms")
	for _, flag := range []string{"exercise_mismatch", "reps_mismatch", "weight_mismatch", "spotter_touch", "video_unclear", "unrelated_video"} {
		s := scores[flag]
		if s == nil {
			continue
		}
		fmt.Printf("%-18s %6d %10s %8s %12d\n", flag, s.cases,
			percent(s.truePositive, s.truePositive+s.falsePositive), percent(s.truePositive, s.truePositive+s.falseNegative), s.falsePositive)
	}
	fmt.Println("\nMismatch cases use the true values plus made-up wrong ones. Keep AI_AUTO_REJECT off if unrelated_video has any false alarm.")
	return nil
}

// scoreClip reuses one model answer for several claims: the true one and made-up wrong ones.
func scoreClip(c clip, result evalResult, scores map[string]*score) {
	check := func(flag string, claim Claim, want bool) {
		s := scores[flag]
		if s == nil {
			s = &score{}
			scores[flag] = s
		}
		s.cases++
		got := slices.Contains(Flags(claim, result.Observation, result.Unrelated), flag)
		switch {
		case got && want:
			s.truePositive++
		case got:
			s.falsePositive++
		case want:
			s.falseNegative++
		}
		if got != want {
			fmt.Printf("  wrong %s on %s: want %t, AI saw %q\n", flag, c.videoURL, want, result.Observation.Summary)
		}
	}

	check("unrelated_video", c.truth, c.content == "unrelated")
	if c.content == "unrelated" {
		return
	}
	check("video_unclear", c.truth, !c.liftVisible)
	if !c.liftVisible {
		return
	}
	wrongExercise, wrongReps, wrongWeight := c.truth, c.truth, c.truth
	wrongExercise.Exercise = "squat"
	if c.truth.Exercise == "squat" {
		wrongExercise.Exercise = "deadlift"
	}
	wrongReps.Reps += 2
	wrongWeight.WeightKg *= 1.3
	check("exercise_mismatch", c.truth, false)
	check("exercise_mismatch", wrongExercise, true)
	check("reps_mismatch", c.truth, false)
	check("reps_mismatch", wrongReps, true)
	if c.truth.WeightKg > 0 {
		check("weight_mismatch", c.truth, false)
		check("weight_mismatch", wrongWeight, true)
	}
	check("spotter_touch", c.truth, c.spotterTouch == "yes")
}

func readClips(path string) ([]clip, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}
	var clips []clip
	for i, row := range rows[min(1, len(rows)):] {
		c, err := parseClip(row)
		if err != nil {
			return nil, fmt.Errorf("%s row %d: %w", path, i+2, err)
		}
		clips = append(clips, c)
	}
	return clips, nil
}

// Columns: video_url,content,exercise,reps,weight_kg,lift_visible,spotter_touch,split
func parseClip(row []string) (clip, error) {
	videoURL, ok := youtubeURL(row[0])
	if !ok {
		return clip{}, errors.New("video_url is not a YouTube link")
	}
	c := clip{videoURL: videoURL, content: row[1], liftVisible: row[5] == "true", spotterTouch: row[6], split: row[7]}
	if c.content != "training" && c.content != "unrelated" {
		return clip{}, errors.New("content must be training or unrelated")
	}
	if c.split != "tune" && c.split != "test" {
		return clip{}, errors.New("split must be tune or test")
	}
	if c.content == "unrelated" || !c.liftVisible {
		return c, nil
	}
	c.truth.Exercise = row[2]
	var err error
	if c.truth.Reps, err = strconv.Atoi(row[3]); err != nil {
		return clip{}, errors.New("reps must be a number")
	}
	if row[4] != "" {
		if c.truth.WeightKg, err = strconv.ParseFloat(row[4], 64); err != nil {
			return clip{}, errors.New("weight_kg must be a number or empty")
		}
	}
	claim := c.truth
	if claim.WeightKg == 0 {
		claim.WeightKg = 1
	}
	if !claim.valid() || (c.spotterTouch != "yes" && c.spotterTouch != "no") {
		return clip{}, errors.New("check exercise, reps, weight_kg and spotter_touch")
	}
	return c, nil
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(part)/float64(whole))
}
