package types

import "time"

// Order represents a prescription order from HIS
type Order struct {
	OrderID       string    `json:"order_id"`
	PatientID     string    `json:"patient_id"`
	DrugName      string    `json:"drug_name"`
	PrescribeTime time.Time `json:"prescribe_time"`
	Department    string    `json:"department"`
}

// PharmacistReview represents a pharmacist review record
type PharmacistReview struct {
	OrderID            string    `json:"order_id"`
	PharmacistReviewTime time.Time `json:"pharmacist_review_time"`
}

// NurseExecute represents a nurse execution record from PDA
type NurseExecute struct {
	OrderID         string    `json:"order_id"`
	NurseExecuteTime time.Time `json:"nurse_execute_time"`
}

// TimelineEntry represents a unified timeline entry combining all three sources
type TimelineEntry struct {
	OrderID             string     `json:"order_id"`
	PatientID           string     `json:"patient_id"`
	DrugName            string     `json:"drug_name"`
	PrescribeTime       *time.Time `json:"prescribe_time,omitempty"`
	PharmacistReviewTime *time.Time `json:"pharmacist_review_time,omitempty"`
	NurseExecuteTime    *time.Time `json:"nurse_execute_time,omitempty"`
	Department          string     `json:"department"`
	TimeDiffMinutes     int        `json:"time_diff_minutes"`
	Status              string     `json:"status"` // "normal", "overtime", "unknown"
}