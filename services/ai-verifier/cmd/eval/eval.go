package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	videocheckhandler "kheun-Lift-backend-go/services/ai-verifier/internal/api/http/handler/videocheck"
	"kheun-Lift-backend-go/services/ai-verifier/internal/config"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
	"kheun-Lift-backend-go/services/ai-verifier/internal/infra/gemini"
	videocheckusecase "kheun-Lift-backend-go/services/ai-verifier/internal/usecase/videocheck"
)

const resultsPath = "eval/results.json"

// evalResult is saved per clip, so new flag rules can be scored without calling Gemini again.
type evalResult struct {
	Observation videocheckhandler.ObservationResponse `json:"observation"`
	Unrelated   bool                                  `json:"unrelated"`
}

type score struct{ truePositive, falsePositive, falseNegative, cases int }

// runEval scores one split of clips.csv: go run ./cmd/eval tune|test
func runEval(ctx context.Context, args []string) error {
	if len(args) != 1 || (args[0] != "tune" && args[0] != "test") {
		return errors.New("usage: go run ./cmd/eval tune|test")
	}
	geminiConfig, err := config.LoadGemini()
	if err != nil {
		return err
	}
	videoCheckUsecase := videocheckusecase.New(gemini.NewVideoAnalyzer(geminiConfig.APIKey, geminiConfig.Model, geminiConfig.BaseURL))
	clips, err := readClips(clipsPath)
	if err != nil {
		return err
	}
	clips = slices.DeleteFunc(clips, func(labelled clip) bool { return labelled.split != args[0] })
	results := map[string]evalResult{}
	if data, err := os.ReadFile(resultsPath); err == nil {
		if err := json.Unmarshal(data, &results); err != nil {
			return fmt.Errorf("%s: %w", resultsPath, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	scores := map[string]*score{}
	for index, labelled := range clips {
		key := geminiConfig.Model + " " + gemini.PromptVersion + " " + labelled.videoURL
		result, saved := results[key]
		if !saved {
			fmt.Printf("%d/%d %s\n", index+1, len(clips), labelled.videoURL)
			observation, unrelated, err := videoCheckUsecase.CheckVideo(ctx, labelled.videoURL)
			if err != nil {
				return fmt.Errorf("finished clips are saved, run again to continue: %w", err)
			}
			result = evalResult{Observation: videocheckhandler.ObservationResponse(observation), Unrelated: unrelated}
			results[key] = result
			data, err := json.MarshalIndent(results, "", "  ")
			if err != nil {
				return err
			}
			if err := os.WriteFile(resultsPath, data, 0o644); err != nil {
				return err
			}
		}
		scoreClip(labelled, result, scores)
	}

	fmt.Printf("\n%s, prompt %s, %d clips (%s)\n", geminiConfig.Model, gemini.PromptVersion, len(clips), args[0])
	fmt.Printf("%-18s %6s %10s %8s %12s\n", "flag", "cases", "precision", "recall", "false alarms")
	for _, flag := range []string{"exercise_mismatch", "reps_mismatch", "weight_mismatch", "spotter_touch", "video_unclear", "unrelated_video"} {
		tally := scores[flag]
		if tally == nil {
			continue
		}
		fmt.Printf("%-18s %6d %10s %8s %12d\n", flag, tally.cases,
			percent(tally.truePositive, tally.truePositive+tally.falsePositive),
			percent(tally.truePositive, tally.truePositive+tally.falseNegative), tally.falsePositive)
	}
	fmt.Println("\nMismatch cases use the true values plus made-up wrong ones. Keep AI_AUTO_REJECT off if unrelated_video has any false alarm.")
	return nil
}

// scoreClip reuses one model answer for several claims: the true one and made-up wrong ones.
func scoreClip(labelled clip, result evalResult, scores map[string]*score) {
	check := func(flag string, claim entity.Claim, want bool) {
		tally := scores[flag]
		if tally == nil {
			tally = &score{}
			scores[flag] = tally
		}
		tally.cases++
		got := slices.Contains(videocheckusecase.Flags(claim, entity.Observation(result.Observation), result.Unrelated), flag)
		switch {
		case got && want:
			tally.truePositive++
		case got:
			tally.falsePositive++
		case want:
			tally.falseNegative++
		}
		if got != want {
			fmt.Printf("  wrong %s on %s: want %t, AI saw %q\n", flag, labelled.videoURL, want, result.Observation.Summary)
		}
	}

	check("unrelated_video", labelled.truth, labelled.content == "unrelated")
	if labelled.content == "unrelated" || labelled.contentOnly {
		return
	}
	check("video_unclear", labelled.truth, !labelled.liftVisible)
	if !labelled.liftVisible {
		return
	}
	wrongExercise, wrongReps, wrongWeight := labelled.truth, labelled.truth, labelled.truth
	wrongExercise.Exercise = "squat"
	if labelled.truth.Exercise == "squat" {
		wrongExercise.Exercise = "deadlift"
	}
	wrongReps.Reps += 2
	wrongWeight.WeightKg *= 1.3
	check("exercise_mismatch", labelled.truth, false)
	check("exercise_mismatch", wrongExercise, true)
	check("reps_mismatch", labelled.truth, false)
	check("reps_mismatch", wrongReps, true)
	if labelled.truth.WeightKg > 0 {
		check("weight_mismatch", labelled.truth, false)
		check("weight_mismatch", wrongWeight, true)
	}
	check("spotter_touch", labelled.truth, labelled.spotterTouch == "yes")
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(part)/float64(whole))
}
