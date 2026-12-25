package entity

import (
	"encoding/json"
	"time"
)

// LiftVideoCheckJob is a claimed queue row with what the check needs to know about its lift.
type LiftVideoCheckJob struct {
	LiftID      int
	UserID      int
	Attempt     int
	VideoURL    string
	Exercise    string
	Weight      float64
	Reps        int
	LiftPending bool // false when the lift was reviewed or deleted
}

type VideoCheckResult struct {
	Flags         []string
	Observation   json.RawMessage // stored as sent, only admins read it
	Model         string
	PromptVersion string
}

// LiftVideoCheckLog is one call to the video checker.
type LiftVideoCheckLog struct {
	LiftID        int
	Attempt       int
	Outcome       string
	Duration      time.Duration
	Model         string
	PromptVersion string
}
