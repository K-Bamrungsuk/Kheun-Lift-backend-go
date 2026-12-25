package videocheck

type CheckRequest struct {
	VideoURL string  `json:"videoUrl"`
	Exercise string  `json:"exercise"`
	WeightKg float64 `json:"weightKg"`
	Reps     int     `json:"reps"`
}

type CheckResponse struct {
	Flags         []string            `json:"flags"`
	Observation   ObservationResponse `json:"observation"`
	Model         string              `json:"model"`
	PromptVersion string              `json:"promptVersion"`
}

type ObservationResponse struct {
	Summary      string   `json:"summary"`
	Content      string   `json:"content"`
	LiftVisible  bool     `json:"liftVisible"`
	Exercise     string   `json:"exercise"`
	Reps         *int     `json:"reps"`
	WeightKg     *float64 `json:"weightKg"`
	SpotterTouch string   `json:"spotterTouch"`
}
