package types

// TimelineNode represents a single node in the timeline with its timestamp and status
type TimelineNode struct {
	OrderID string  `json:"order_id"`
	Stage   string  `json:"stage"` // "prescribe", "pharmacist_review", "nurse_execute"
	Time    *string `json:"time,omitempty"`
	Status  string  `json:"status"` // "ok", "unknown", "overtime"
}

// AlignmentResult contains the result of aligning multiple timeline entries
type AlignmentResult struct {
	OrderID         string          `json:"order_id"`
	PatientID       string          `json:"patient_id"`
	DrugName        string          `json:"drug_name"`
	Department      string          `json:"department"`
	PrescribeTime   *string         `json:"prescribe_time,omitempty"`
	ReviewTime      *string         `json:"review_time,omitempty"`
	ExecuteTime     *string         `json:"execute_time,omitempty"`
	TimeDiffMinutes int             `json:"time_diff_minutes"`
	Nodes           []TimelineNode  `json:"nodes"`
}