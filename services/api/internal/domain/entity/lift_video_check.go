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
	Observation   json.RawMessage // stored as sent; the admin pages and the stats query read it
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

// LiftVideoCheckDecisions is what admins decided on a group of lifts. Rejected includes revoked lifts.
// A lift that was deleted before a decision counts only in Lifts.
type LiftVideoCheckDecisions struct {
	Lifts    int
	Verified int
	Rejected int
	Pending  int
}

type LiftVideoCheckFlagStats struct {
	Flag      string
	Lifts     int
	Verified  int
	Rejected  int
	Confirmed int // the part of Rejected whose category matches the flag
	Pending   int
}

// LiftVideoCheckUnclear is how often the AI could not tell one of these four. That raises no flag about it.
type LiftVideoCheckUnclear struct {
	OutOf        int // lifts where the AI saw at least one full rep
	Exercise     int
	Reps         int
	Weight       int
	SpotterTouch int
}

// LiftVideoCheckStats counts lifts, not calls to the video checker. Each lift is in one result.
type LiftVideoCheckStats struct {
	Flagged      LiftVideoCheckDecisions
	Unflagged    LiftVideoCheckDecisions
	AutoRejected int
	Overturned   int // auto-rejected, but an admin saw a real lift in the same video on another lift of the owner
	Missed       int // unflagged, then rejected for something the AI has a flag for
	CantOpen     int
	Failed       int
	Waiting      int
	Unclear      LiftVideoCheckUnclear
	Flags        []LiftVideoCheckFlagStats // only the flagged lifts
}
