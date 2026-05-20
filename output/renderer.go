package output

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"anti-microbial-collaboration-timeline/pkg/types"
)

// TableStyle defines the style for terminal table rendering
type TableStyle struct {
	HeaderColor  string
	OvertimeColor string
	NormalColor   string
	UnknownColor  string
	ResetColor    string
}

// DefaultTableStyle returns the default table style with ANSI colors
func DefaultTableStyle() TableStyle {
	return TableStyle{
		HeaderColor:   "\033[1;36m", // Bold cyan
		OvertimeColor: "\033[1;31m", // Bold red
		NormalColor:   "\033[1;32m", // Bold green
		UnknownColor:  "\033[1;33m", // Bold yellow
		ResetColor:    "\033[0m",
	}
}

// formatTime formats a time pointer to string
func formatTime(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format("2006-01-02 15:04:05")
}

// formatTimeDiff formats time difference in minutes
func formatTimeDiff(minutes int) string {
	if minutes == 0 {
		return "-"
	}
	return fmt.Sprintf("%d 分钟", minutes)
}

// getStatusIcon returns an icon for the status
func getStatusIcon(status string) string {
	switch status {
	case "overtime":
		return "✗"
	case "normal":
		return "✓"
	case "unknown":
		return "?"
	default:
		return "-"
	}
}

// getStatusColor returns the ANSI color code for status
func (s TableStyle) getStatusColor(status string) string {
	switch status {
	case "overtime":
		return s.OvertimeColor
	case "normal":
		return s.NormalColor
	case "unknown":
		return s.UnknownColor
	default:
		return s.ResetColor
	}
}

// RenderTable renders timeline entries as a terminal table
func RenderTable(entries []types.TimelineEntry, thresholdMinutes int) {
	style := DefaultTableStyle()

	// Calculate column widths
	colWidths := map[string]int{
		"order_id":    10,
		"patient_id":  10,
		"drug_name":   24,
		"department":  10,
		"prescribe":   20,
		"review":      20,
		"execute":     20,
		"time_diff":   12,
		"status":      8,
	}

	// Print header
	fmt.Println(style.HeaderColor + "\n╔════════════════════════════════════════════════════════════════════════════════════════════════════╗" + style.ResetColor)
	fmt.Printf(style.HeaderColor+"║%*s║%*s║%*s║%*s║%*s║%*s║%*s║%*s║%*s║\n"+style.ResetColor,
		-colWidths["order_id"], "order_id",
		-colWidths["patient_id"], "patient_id",
		-colWidths["drug_name"], "drug_name",
		-colWidths["department"], "department",
		-colWidths["prescribe"], "prescribe_time",
		-colWidths["review"], "review_time",
		-colWidths["execute"], "execute_time",
		-colWidths["time_diff"], "time_diff",
		-colWidths["status"], "status")

	fmt.Println(style.HeaderColor + "╠════════════════════════════════════════════════════════════════════════════════════════════════════╣" + style.ResetColor)

	// Print rows
	for _, entry := range entries {
		statusColor := style.getStatusColor(entry.Status)
		statusIcon := getStatusIcon(entry.Status)
		statusStr := statusColor + statusIcon + style.ResetColor

		prescribeStr := formatTime(entry.PrescribeTime)
		reviewStr := formatTime(entry.PharmacistReviewTime)
		executeStr := formatTime(entry.NurseExecuteTime)
		timeDiffStr := formatTimeDiff(entry.TimeDiffMinutes)

		// Truncate drug_name if too long
		drugName := entry.DrugName
		if len(drugName) > 22 {
			drugName = drugName[:20] + "..."
		}

		fmt.Printf("║ %-*s ║ %-*s ║ %-*s ║ %-*s ║ %-*s ║ %-*s ║ %-*s ║ %*s %s ║\n",
			colWidths["order_id"]-1, entry.OrderID,
			colWidths["patient_id"]-1, entry.PatientID,
			colWidths["drug_name"]-1, drugName,
			colWidths["department"]-1, entry.Department,
			colWidths["prescribe"]-1, prescribeStr,
			colWidths["review"]-1, reviewStr,
			colWidths["execute"]-1, executeStr,
			-colWidths["time_diff"], timeDiffStr,
			statusStr)
	}

	fmt.Println(style.HeaderColor + "╚════════════════════════════════════════════════════════════════════════════════════════════════════╝" + style.ResetColor)

	// Print summary
	overtimeCount := 0
	normalCount := 0
	unknownCount := 0
	maxWaitMinutes := 0

	for _, entry := range entries {
		switch entry.Status {
		case "overtime":
			overtimeCount++
			if entry.TimeDiffMinutes > maxWaitMinutes {
				maxWaitMinutes = entry.TimeDiffMinutes
			}
		case "normal":
			normalCount++
		case "unknown":
			unknownCount++
		}
	}

	fmt.Println()
	if overtimeCount > 0 {
		fmt.Printf("%s⚠ 超时病例 %d 条，最长等待 %d 分钟（阈值 %d 分钟）%s\n",
			style.OvertimeColor, overtimeCount, maxWaitMinutes, thresholdMinutes, style.ResetColor)
	}
	if normalCount > 0 {
		fmt.Printf("%s✓ 正常病例 %d 条%s\n", style.NormalColor, normalCount, style.ResetColor)
	}
	if unknownCount > 0 {
		fmt.Printf("%s? 状态未知 %d 条（请人工复核）%s\n", style.UnknownColor, unknownCount, style.ResetColor)
	}
	fmt.Println()
}

// RenderSummary prints a summary of the timeline analysis
func RenderSummary(entries []types.TimelineEntry, thresholdMinutes int) {
	style := DefaultTableStyle()

	overtimeCount := 0
	normalCount := 0
	unknownCount := 0

	for _, entry := range entries {
		switch entry.Status {
		case "overtime":
			overtimeCount++
		case "normal":
			normalCount++
		case "unknown":
			unknownCount++
		}
	}

	total := len(entries)
	fmt.Println()
	fmt.Println(style.HeaderColor + "═══════════════════════════════════" + style.ResetColor)
	fmt.Printf("  总计: %d 条记录\n", total)
	fmt.Printf("  超时: %d 条\n", overtimeCount)
	fmt.Printf("  正常: %d 条\n", normalCount)
	fmt.Printf("  未知: %d 条\n", unknownCount)
	fmt.Println(style.HeaderColor + "═══════════════════════════════════" + style.ResetColor)
	fmt.Println()
}

// ExportCSV exports timeline entries to a CSV file for sign-off
func ExportCSV(entries []types.TimelineEntry, outputPath string, thresholdMinutes int) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("无法创建 CSV 文件: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"order_id",
		"patient_id",
		"drug_name",
		"department",
		"prescribe_time",
		"pharmacist_review_time",
		"nurse_execute_time",
		"time_diff_minutes",
		"status",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入 CSV 表头失败: %w", err)
	}

	// Write overtime entries (priority)
	overtimeEntries := filterOvertimeEntries(entries)

	// If no overtime entries, include all entries
	toExport := overtimeEntries
	if len(toExport) == 0 {
		toExport = entries
	}

	for _, entry := range toExport {
		record := []string{
			entry.OrderID,
			entry.PatientID,
			entry.DrugName,
			entry.Department,
			formatTime(entry.PrescribeTime),
			formatTime(entry.PharmacistReviewTime),
			formatTime(entry.NurseExecuteTime),
			strconv.Itoa(entry.TimeDiffMinutes),
			entry.Status,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入 CSV 记录失败: %w", err)
		}
	}

	return nil
}

// ExportCSVAll exports all timeline entries to CSV
func ExportCSVAll(entries []types.TimelineEntry, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("无法创建 CSV 文件: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"order_id",
		"patient_id",
		"drug_name",
		"department",
		"prescribe_time",
		"pharmacist_review_time",
		"nurse_execute_time",
		"time_diff_minutes",
		"status",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入 CSV 表头失败: %w", err)
	}

	for _, entry := range entries {
		record := []string{
			entry.OrderID,
			entry.PatientID,
			entry.DrugName,
			entry.Department,
			formatTime(entry.PrescribeTime),
			formatTime(entry.PharmacistReviewTime),
			formatTime(entry.NurseExecuteTime),
			strconv.Itoa(entry.TimeDiffMinutes),
			entry.Status,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入 CSV 记录失败: %w", err)
		}
	}

	return nil
}

// filterOvertimeEntries filters entries with overtime status
func filterOvertimeEntries(entries []types.TimelineEntry) []types.TimelineEntry {
	var result []types.TimelineEntry
	for _, entry := range entries {
		if entry.Status == "overtime" {
			result = append(result, entry)
		}
	}
	return result
}

// ExportCSVWithMetadata exports entries with metadata header
func ExportCSVWithMetadata(entries []types.TimelineEntry, outputPath string, thresholdMinutes int, generateTime time.Time) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("无法创建 CSV 文件: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write metadata header
	writer.Write([]string{"# 生成时间", generateTime.Format("2006-01-02 15:04:05")})
	writer.Write([]string{"# 超时阈值(分钟)", strconv.Itoa(thresholdMinutes)})
	writer.Write([]string{"# 总记录数", strconv.Itoa(len(entries))})
	writer.Write([]string{"# 超时记录数", strconv.Itoa(len(filterOvertimeEntries(entries)))})
	writer.Write([]string{}) // Empty line as separator

	// Write actual header
	header := []string{
		"order_id",
		"patient_id",
		"drug_name",
		"department",
		"prescribe_time",
		"pharmacist_review_time",
		"nurse_execute_time",
		"time_diff_minutes",
		"status",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入 CSV 表头失败: %w", err)
	}

	// Write overtime entries first
	for _, entry := range entries {
		if entry.Status == "overtime" {
			record := []string{
				entry.OrderID,
				entry.PatientID,
				entry.DrugName,
				entry.Department,
				formatTime(entry.PrescribeTime),
				formatTime(entry.PharmacistReviewTime),
				formatTime(entry.NurseExecuteTime),
				strconv.Itoa(entry.TimeDiffMinutes),
				entry.Status,
			}
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("写入 CSV 记录失败: %w", err)
			}
		}
	}

	return nil
}

// RenderJSON renders entries as JSON for integration with Python checker
func RenderJSON(entries []types.TimelineEntry) (string, error) {
	var sb strings.Builder

	sb.WriteString("[")
	for i, entry := range entries {
		if i > 0 {
			sb.WriteString(",")
		}

		prescribeTime := ""
		if entry.PrescribeTime != nil {
			prescribeTime = entry.PrescribeTime.Format("2006-01-02 15:04:05")
		}
		reviewTime := ""
		if entry.PharmacistReviewTime != nil {
			reviewTime = entry.PharmacistReviewTime.Format("2006-01-02 15:04:05")
		}
		executeTime := ""
		if entry.NurseExecuteTime != nil {
			executeTime = entry.NurseExecuteTime.Format("2006-01-02 15:04:05")
		}

		entryJSON := fmt.Sprintf(
			`{"order_id":"%s","patient_id":"%s","drug_name":"%s","department":"%s","prescribe_time":%s,"pharmacist_review_time":%s,"nurse_execute_time":%s,"time_diff_minutes":%d,"status":"%s"}`,
			entry.OrderID,
			entry.PatientID,
			strings.ReplaceAll(entry.DrugName, `"`, `\"`),
			entry.Department,
			nullableString(prescribeTime),
			nullableString(reviewTime),
			nullableString(executeTime),
			entry.TimeDiffMinutes,
			entry.Status,
		)
		sb.WriteString(entryJSON)
	}
	sb.WriteString("]")

	return sb.String(), nil
}

// nullableString returns a JSON-formatted nullable string
func nullableString(s string) string {
	if s == "" {
		return "null"
	}
	return fmt.Sprintf(`"%s"`, s)
}