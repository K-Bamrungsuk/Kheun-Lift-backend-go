package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
)

const clipsPath = "eval/clips.csv"

// clip is one row of clips.csv: what a person saw, written down before the model watched it.
type clip struct {
	videoURL     string
	content      string
	liftVisible  bool
	spotterTouch string
	split        string
	contentOnly  bool         // the other columns are empty: score only unrelated_video
	truth        entity.Claim // WeightKg is 0 when unknown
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
	for index, row := range rows[min(1, len(rows)):] {
		parsed, err := parseClip(row)
		if err != nil {
			return nil, fmt.Errorf("%s row %d: %w", path, index+2, err)
		}
		clips = append(clips, parsed)
	}
	return clips, nil
}

// Columns: video_url,content,exercise,reps,weight_kg,lift_visible,spotter_touch,split
func parseClip(row []string) (clip, error) {
	videoURL, ok := entity.YouTubeURL(row[0])
	if !ok {
		return clip{}, errors.New("video_url is not a YouTube link")
	}
	parsed := clip{videoURL: videoURL, content: row[1], liftVisible: row[5] == "true", spotterTouch: row[6], split: row[7]}
	if parsed.content != "training" && parsed.content != "unrelated" {
		return clip{}, errors.New("content must be training or unrelated")
	}
	if parsed.split != "tune" && parsed.split != "test" {
		return clip{}, errors.New("split must be tune or test")
	}
	if strings.Join(row[2:7], "") == "" {
		parsed.contentOnly = true
		return parsed, nil
	}
	if row[5] != "true" && row[5] != "false" {
		return clip{}, errors.New("lift_visible must be true or false")
	}
	if parsed.content == "unrelated" || !parsed.liftVisible {
		return parsed, nil
	}
	parsed.truth.Exercise = row[2]
	var err error
	if parsed.truth.Reps, err = strconv.Atoi(row[3]); err != nil {
		return clip{}, errors.New("reps must be a number")
	}
	if row[4] != "" {
		if parsed.truth.WeightKg, err = strconv.ParseFloat(row[4], 64); err != nil {
			return clip{}, errors.New("weight_kg must be a number or empty")
		}
	}
	claim := parsed.truth
	if claim.WeightKg == 0 {
		claim.WeightKg = 1
	}
	if !claim.Valid() || (parsed.spotterTouch != "yes" && parsed.spotterTouch != "no") {
		return clip{}, errors.New("check exercise, reps, weight_kg and spotter_touch")
	}
	return parsed, nil
}
