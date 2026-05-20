package aligner

import (
	"anti-microbial-collaboration-timeline/internal/parser"
	"anti-microbial-collaboration-timeline/pkg/types"
	"os"
	"testing"
	"time"
)

// Helper: create temp CSV file
func createTempCSV(content string) (string, error) {
	file, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, err = file.WriteString(content)
	if err != nil {
		return "", err
	}
	return file.Name(), nil
}

// Helper: parse time string
func parseTestTime(s string) time.Time {
	t, _ := time.Parse("2006-01-02 15:04:05", s)
	return t
}

func TestAlignTimeline_Normal(t *testing.T) {
	// Normal case: all three stages present, no overtime
	orders := map[string][]parser.Order{
		"ORD001": {
			{OrderID: "ORD001", PatientID: "P001", DrugName: "头孢", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD001": {
			{OrderID: "ORD001", PharmacistReviewTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD001": {
			{OrderID: "ORD001", NurseExecuteTime: parseTestTime("2026-05-21 08:10:00")},
		},
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.OrderID != "ORD001" {
		t.Errorf("Expected OrderID ORD001, got %s", entry.OrderID)
	}
	if entry.Status != "normal" {
		t.Errorf("Expected status normal, got %s", entry.Status)
	}
	// 10 minutes between review and execute
	if entry.TimeDiffMinutes != 5 {
		t.Errorf("Expected TimeDiffMinutes 5 (8:10-8:05), got %d", entry.TimeDiffMinutes)
	}
}

func TestAlignTimeline_Overtime(t *testing.T) {
	// Overtime case: execute time is before review time
	orders := map[string][]parser.Order{
		"ORD002": {
			{OrderID: "ORD002", PatientID: "P002", DrugName: "青霉素", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD002": {
			{OrderID: "ORD002", PharmacistReviewTime: parseTestTime("2026-05-21 08:30:00")}, // 审核 8:30
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD002": {
			{OrderID: "ORD002", NurseExecuteTime: parseTestTime("2026-05-21 08:10:00")}, // 执行 8:10 - 早于审核！
		},
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Status != "overtime" {
		t.Errorf("Expected status overtime, got %s", entry.Status)
	}
}

func TestAlignTimeline_MissingData(t *testing.T) {
	// Missing case: pharmacist review missing
	orders := map[string][]parser.Order{
		"ORD003": {
			{OrderID: "ORD003", PatientID: "P003", DrugName: "阿莫西林", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "外科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{} // 空
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD003": {
			{OrderID: "ORD003", NurseExecuteTime: parseTestTime("2026-05-21 08:20:00")},
		},
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown (missing review), got %s", entry.Status)
	}
	if entry.PharmacistReviewTime != nil {
		t.Errorf("Expected nil PharmacistReviewTime, got value")
	}
}

func TestAlignTimeline_AllMissing(t *testing.T) {
	// Only HIS order, no pharmacist or nurse data
	orders := map[string][]parser.Order{
		"ORD004": {
			{OrderID: "ORD004", PatientID: "P004", DrugName: "红霉素", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "儿科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{}
	nurseExecutes := map[string][]parser.NurseExecute{}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown when all times missing, got %s", entry.Status)
	}
}

func TestAlignTimeline_MultipleOrders(t *testing.T) {
	// Multiple orders for different patients
	orders := map[string][]parser.Order{
		"ORD005": {
			{OrderID: "ORD005", PatientID: "P005", DrugName: "头孢", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
		"ORD006": {
			{OrderID: "ORD006", PatientID: "P006", DrugName: "青霉素", PrescribeTime: parseTestTime("2026-05-21 09:00:00"), Department: "外科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD005": {
			{OrderID: "ORD005", PharmacistReviewTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD005": {
			{OrderID: "ORD005", NurseExecuteTime: parseTestTime("2026-05-21 08:10:00")},
		},
		"ORD006": {
			{OrderID: "ORD006", NurseExecuteTime: parseTestTime("2026-05-21 09:20:00")},
		},
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("Expected 2 entries, got %d", len(entries))
	}
}

func TestAlignTimeline_DriftTolerance(t *testing.T) {
	// Test time drift tolerance (±5 minutes)
	config := &TimeAlignConfig{DriftToleranceMinutes: 5}

	orders := map[string][]parser.Order{
		"ORD007": {
			{OrderID: "ORD007", PatientID: "P007", DrugName: "庆大霉素", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	// 审核时间比开嘱早 6 分钟，超过5分钟容差
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD007": {
			{OrderID: "ORD007", PharmacistReviewTime: parseTestTime("2026-05-21 07:54:00")}, // 早于开嘱 6 分钟
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD007": {
			{OrderID: "ORD007", NurseExecuteTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}

	entries, err := AlignTimelineAdvanced(orders, pharmacistReviews, nurseExecutes, config, 30)
	if err != nil {
		t.Fatalf("AlignTimelineAdvanced failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	// 由于审核时间早于开嘱时间，应被标记为 overtime
	entry := entries[0]
	if entry.Status != "overtime" {
		t.Errorf("Expected status overtime for review before prescribe, got %s", entry.Status)
	}
}

func TestGetOvertimeEntries(t *testing.T) {
	entries := []types.TimelineEntry{
		{OrderID: "ORD001", Status: "normal"},
		{OrderID: "ORD002", Status: "overtime"},
		{OrderID: "ORD003", Status: "unknown"},
		{OrderID: "ORD004", Status: "overtime"},
	}

	overtime := GetOvertimeEntries(entries)
	if len(overtime) != 2 {
		t.Errorf("Expected 2 overtime entries, got %d", len(overtime))
	}
}

func TestGetUnknownEntries(t *testing.T) {
	entries := []types.TimelineEntry{
		{OrderID: "ORD001", Status: "normal"},
		{OrderID: "ORD002", Status: "overtime"},
		{OrderID: "ORD003", Status: "unknown"},
		{OrderID: "ORD004", Status: "unknown"},
	}

	unknown := GetUnknownEntries(entries)
	if len(unknown) != 2 {
		t.Errorf("Expected 2 unknown entries, got %d", len(unknown))
	}
}

func TestValidateTimeConsistency(t *testing.T) {
	// Valid order
	validEntry := types.TimelineEntry{
		OrderID:             "ORD001",
		PrescribeTime:       func() *time.Time { t := parseTestTime("2026-05-21 08:00:00"); return &t }(),
		PharmacistReviewTime: func() *time.Time { t := parseTestTime("2026-05-21 08:05:00"); return &t }(),
		NurseExecuteTime:     func() *time.Time { t := parseTestTime("2026-05-21 08:10:00"); return &t }(),
	}

	err := ValidateTimeConsistency(validEntry)
	if err != nil {
		t.Errorf("Expected no error for valid entry, got %v", err)
	}

	// Invalid order: execute before review
	invalidEntry := types.TimelineEntry{
		OrderID:             "ORD002",
		PrescribeTime:       func() *time.Time { t := parseTestTime("2026-05-21 08:00:00"); return &t }(),
		PharmacistReviewTime: func() *time.Time { t := parseTestTime("2026-05-21 08:10:00"); return &t }(),
		NurseExecuteTime:     func() *time.Time { t := parseTestTime("2026-05-21 08:05:00"); return &t }(),
	}

	err = ValidateTimeConsistency(invalidEntry)
	if err == nil {
		t.Errorf("Expected error for invalid entry (execute before review)")
	}
}

// TestAlignTimeline_DriftBoundary_WithinTolerance tests that 4-minute drift (within ±5 min tolerance) passes
func TestAlignTimeline_DriftBoundary_WithinTolerance(t *testing.T) {
	config := &TimeAlignConfig{DriftToleranceMinutes: 5}
	orders := map[string][]parser.Order{
		"ORD_D1": {
			{OrderID: "ORD_D1", PatientID: "P001", DrugName: "头孢", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	// 审核时间比开嘱早 4 分钟，在 5 分钟容差内
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD_D1": {
			{OrderID: "ORD_D1", PharmacistReviewTime: parseTestTime("2026-05-21 07:56:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD_D1": {
			{OrderID: "ORD_D1", NurseExecuteTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}

	entries, err := AlignTimelineAdvanced(orders, pharmacistReviews, nurseExecutes, config, 30)
	if err != nil {
		t.Fatalf("AlignTimelineAdvanced failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	// 4分钟漂移在容差内，但时间顺序仍然异常（审核早于开嘱），应标记为 unknown
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown for 4-min drift within tolerance, got %s", entry.Status)
	}
}

// TestAlignTimeline_DriftBoundary_ExceedsTolerance tests that 6-minute drift (exceeds ±5 min tolerance) is flagged red
func TestAlignTimeline_DriftBoundary_ExceedsTolerance(t *testing.T) {
	config := &TimeAlignConfig{DriftToleranceMinutes: 5}
	orders := map[string][]parser.Order{
		"ORD_D2": {
			{OrderID: "ORD_D2", PatientID: "P002", DrugName: "青霉素", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	// 审核时间比开嘱早 6 分钟，超过 5 分钟容差
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD_D2": {
			{OrderID: "ORD_D2", PharmacistReviewTime: parseTestTime("2026-05-21 07:54:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD_D2": {
			{OrderID: "ORD_D2", NurseExecuteTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}

	entries, err := AlignTimelineAdvanced(orders, pharmacistReviews, nurseExecutes, config, 30)
	if err != nil {
		t.Fatalf("AlignTimelineAdvanced failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	// 6分钟漂移超出容差，应标记为 overtime
	if entry.Status != "overtime" {
		t.Errorf("Expected status overtime for 6-min drift exceeding tolerance, got %s", entry.Status)
	}
}

// TestAlignTimeline_EmptyTimestamp_NilPrescribeTime tests handling when prescribe time is nil
func TestAlignTimeline_EmptyTimestamp_NilPrescribeTime(t *testing.T) {
	orders := map[string][]parser.Order{
		"ORD_E1": {
			{OrderID: "ORD_E1", PatientID: "P001", DrugName: "头孢", Department: "内科"}, // nil PrescribeTime
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD_E1": {
			{OrderID: "ORD_E1", PharmacistReviewTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD_E1": {
			{OrderID: "ORD_E1", NurseExecuteTime: parseTestTime("2026-05-21 08:10:00")},
		},
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	// 无开嘱时间但有审核和执行时间，应计算时间差
	if entry.PrescribeTime != nil {
		t.Errorf("Expected nil PrescribeTime, got value")
	}
	if entry.PharmacistReviewTime == nil {
		t.Errorf("Expected PharmacistReviewTime to be set")
	}
	if entry.NurseExecuteTime == nil {
		t.Errorf("Expected NurseExecuteTime to be set")
	}
	// 审核到执行 5 分钟，未超 30 分钟阈值，应为 normal
	if entry.Status != "normal" {
		t.Errorf("Expected status normal for nil prescribe with valid review/execute, got %s", entry.Status)
	}
}

// TestAlignTimeline_EmptyTimestamp_NilReviewTime tests handling when pharmacist review time is nil
func TestAlignTimeline_EmptyTimestamp_NilReviewTime(t *testing.T) {
	orders := map[string][]parser.Order{
		"ORD_E2": {
			{OrderID: "ORD_E2", PatientID: "P002", DrugName: "青霉素", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{} // 无审核记录
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD_E2": {
			{OrderID: "ORD_E2", NurseExecuteTime: parseTestTime("2026-05-21 08:10:00")},
		},
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.PharmacistReviewTime != nil {
		t.Errorf("Expected nil PharmacistReviewTime, got value")
	}
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown when review time missing, got %s", entry.Status)
	}
}

// TestAlignTimeline_EmptyTimestamp_NilExecuteTime tests handling when nurse execute time is nil
func TestAlignTimeline_EmptyTimestamp_NilExecuteTime(t *testing.T) {
	orders := map[string][]parser.Order{
		"ORD_E3": {
			{OrderID: "ORD_E3", PatientID: "P003", DrugName: "阿莫西林", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "外科"},
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD_E3": {
			{OrderID: "ORD_E3", PharmacistReviewTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{} // 无执行记录

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.NurseExecuteTime != nil {
		t.Errorf("Expected nil NurseExecuteTime, got value")
	}
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown when execute time missing, got %s", entry.Status)
	}
}

// TestAlignTimeline_EmptyTimestamp_AllNil tests handling when all timestamps are nil except order info
func TestAlignTimeline_EmptyTimestamp_AllNil(t *testing.T) {
	orders := map[string][]parser.Order{
		"ORD_E4": {
			{OrderID: "ORD_E4", PatientID: "P004", DrugName: "红霉素", Department: "儿科"}, // 所有时间字段均为 nil
		},
	}
	pharmacistReviews := map[string][]parser.PharmacistReview{}
	nurseExecutes := map[string][]parser.NurseExecute{}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, nil)
	if err != nil {
		t.Fatalf("AlignTimeline failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.PrescribeTime != nil {
		t.Errorf("Expected nil PrescribeTime, got value")
	}
	if entry.PharmacistReviewTime != nil {
		t.Errorf("Expected nil PharmacistReviewTime, got value")
	}
	if entry.NurseExecuteTime != nil {
		t.Errorf("Expected nil NurseExecuteTime, got value")
	}
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown when all times nil, got %s", entry.Status)
	}
}

// TestAlignTimeline_DriftExactBoundary tests exact boundary: exactly 5 minutes (at tolerance)
func TestAlignTimeline_DriftExactBoundary(t *testing.T) {
	config := &TimeAlignConfig{DriftToleranceMinutes: 5}
	orders := map[string][]parser.Order{
		"ORD_D3": {
			{OrderID: "ORD_D3", PatientID: "P003", DrugName: "庆大霉素", PrescribeTime: parseTestTime("2026-05-21 08:00:00"), Department: "内科"},
		},
	}
	// 审核时间比开嘱早 exactly 5 分钟
	pharmacistReviews := map[string][]parser.PharmacistReview{
		"ORD_D3": {
			{OrderID: "ORD_D3", PharmacistReviewTime: parseTestTime("2026-05-21 07:55:00")},
		},
	}
	nurseExecutes := map[string][]parser.NurseExecute{
		"ORD_D3": {
			{OrderID: "ORD_D3", NurseExecuteTime: parseTestTime("2026-05-21 08:05:00")},
		},
	}

	entries, err := AlignTimelineAdvanced(orders, pharmacistReviews, nurseExecutes, config, 30)
	if err != nil {
		t.Fatalf("AlignTimelineAdvanced failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	// exactly 5 分钟不算超容差，但由于审核早于开嘱，时间顺序异常仍标记 unknown
	if entry.Status != "unknown" {
		t.Errorf("Expected status unknown for exactly 5-min drift (at tolerance), got %s", entry.Status)
	}
}