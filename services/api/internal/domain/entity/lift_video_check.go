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

// LiftVideoCheck is the state of a lift's check and what the AI saw.
type LiftVideoCheck struct {
	Status       string
	Flags        []string
	Observation  json.RawMessage
	ErrorCode    *string
	AutoRejected bool
	Attempts     int
	CheckedAt    *time.Time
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

// LiftVideoCheckLogForAdmin is a saved log row with its lift. Model and PromptVersion are nil when the call failed.
type LiftVideoCheckLogForAdmin struct {
	ID            int
	Attempt       int
	Outcome       string
	DurationMs    int
	Model         *string
	PromptVersion *string
	CreatedAt     time.Time
	Lift          LiftForAdmin
}

type LiftVideoCheckLogCounts struct {
	Checked      int
	AutoRejected int
	Failed       int
}

type LiftVideoCheckLogPage struct {
	Logs     []LiftVideoCheckLogForAdmin
	Total    int
	PageSize int
	Counts   LiftVideoCheckLogCounts
}
