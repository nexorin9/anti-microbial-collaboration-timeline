package aligner

import (
	"anti-microbial-collaboration-timeline/internal/parser"
	"anti-microbial-collaboration-timeline/pkg/types"
	"fmt"
	"time"
)

// TimeAlignConfig 时间对齐配置
type TimeAlignConfig struct {
	DriftToleranceMinutes int // 时间漂移容差（分钟），默认5分钟
}

// DefaultConfig 默认配置
var DefaultConfig = TimeAlignConfig{
	DriftToleranceMinutes: 5,
}

// setTimeIfValid sets entry field to pointer only if time is not zero
func setTimeIfValid(entry *types.TimelineEntry, t time.Time, setPrescribe, setReview, setExecute bool) {
	if t.IsZero() {
		return
	}
	if setPrescribe {
		entry.PrescribeTime = &t
	}
	if setReview {
		entry.PharmacistReviewTime = &t
	}
	if setExecute {
		entry.NurseExecuteTime = &t
	}
}

// AlignTimeline 将三个数据源的时间线按 order_id 关联
// 返回统一的 TimelineEntry 列表
func AlignTimeline(orders map[string][]parser.Order, pharmacistReviews map[string][]parser.PharmacistReview, nurseExecutes map[string][]parser.NurseExecute, config *TimeAlignConfig) ([]types.TimelineEntry, error) {
	if config == nil {
		config = &DefaultConfig
	}

	var entries []types.TimelineEntry

	// 按 order_id 遍历所有订单
	for orderID, orderList := range orders {
		for _, order := range orderList {
			entry := types.TimelineEntry{
				OrderID:   orderID,
				PatientID: order.PatientID,
				DrugName:  order.DrugName,
				Department: order.Department,
			}

			// 设置开嘱时间（仅当时间有效（非零）时才设置指针）
			setTimeIfValid(&entry, order.PrescribeTime, true, false, false)

			// 获取药师审核时间
			if reviews, ok := pharmacistReviews[orderID]; ok && len(reviews) > 0 {
				setTimeIfValid(&entry, reviews[0].PharmacistReviewTime, false, true, false)
			}

			// 获取护士执行时间
			if execs, ok := nurseExecutes[orderID]; ok && len(execs) > 0 {
				setTimeIfValid(&entry, execs[0].NurseExecuteTime, false, false, true)
			}

			// 计算时间差和状态
			entry = calculateTimeDiff(entry, config.DriftToleranceMinutes)

			entries = append(entries, entry)
		}
	}

	// 处理只有药师记录没有 HIS 订单的情况（孤立的审核记录）
	for orderID, reviewList := range pharmacistReviews {
		// 检查是否已经在上面的循环中处理过
		if _, ok := orders[orderID]; ok {
			continue
		}
		for _, review := range reviewList {
			entry := types.TimelineEntry{
				OrderID: orderID,
				Status:  "unknown",
			}
			setTimeIfValid(&entry, review.PharmacistReviewTime, false, true, false)
			entries = append(entries, entry)
		}
	}

	// 处理只有护士记录没有 HIS 订单的情况（孤立的执行记录）
	for orderID, execList := range nurseExecutes {
		// 检查是否已经在上面的循环中处理过
		if _, ok := orders[orderID]; ok {
			continue
		}
		if _, ok := pharmacistReviews[orderID]; ok {
			continue
		}
		for _, exec := range execList {
			entry := types.TimelineEntry{
				OrderID: orderID,
				Status:  "unknown",
			}
			setTimeIfValid(&entry, exec.NurseExecuteTime, false, false, true)
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

// calculateTimeDiff 计算时间差并判断状态
// thresholdMinutes 用于判断是否超时（审核到执行的时间差）
// driftToleranceMinutes 用于判断开嘱到审核的时间漂移是否在容差内
func calculateTimeDiff(entry types.TimelineEntry, thresholdMinutes int) types.TimelineEntry {
	// 至少需要有审核时间和执行时间才能计算时间差
	if entry.PharmacistReviewTime == nil || entry.NurseExecuteTime == nil {
		entry.Status = "unknown"
		entry.TimeDiffMinutes = 0
		return entry
	}

	// 检查是否有时间顺序问题：审核时间早于开嘱时间
	if entry.PrescribeTime != nil && entry.PharmacistReviewTime.Before(*entry.PrescribeTime) {
		// 检查时间漂移是否在容差内（使用全局 DefaultConfig.DriftToleranceMinutes）
		drift := entry.PrescribeTime.Sub(*entry.PharmacistReviewTime)
		driftMinutes := int(drift.Minutes())
		if driftMinutes <= DefaultConfig.DriftToleranceMinutes {
			// 漂移在容差内，标记为 unknown（需要人工复核）
			entry.Status = "unknown"
		} else {
			// 漂移超出容差，标记为 overtime
			entry.Status = "overtime"
		}
		entry.TimeDiffMinutes = 0
		return entry
	}

	// 检查执行时间是否早于审核时间
	if entry.NurseExecuteTime.Before(*entry.PharmacistReviewTime) {
		entry.Status = "overtime"
		entry.TimeDiffMinutes = int(entry.PharmacistReviewTime.Sub(*entry.NurseExecuteTime).Minutes())
		return entry
	}

	// 计算审核到执行的时间差
	diff := entry.NurseExecuteTime.Sub(*entry.PharmacistReviewTime)
	entry.TimeDiffMinutes = int(diff.Minutes())

	// 判断是否超时
	if entry.TimeDiffMinutes > thresholdMinutes {
		entry.Status = "overtime"
	} else {
		entry.Status = "normal"
	}

	return entry
}

// AlignTimelineAdvanced 高级对齐，支持时间漂移容差检测
func AlignTimelineAdvanced(orders map[string][]parser.Order, pharmacistReviews map[string][]parser.PharmacistReview, nurseExecutes map[string][]parser.NurseExecute, config *TimeAlignConfig, thresholdMinutes int) ([]types.TimelineEntry, error) {
	if config == nil {
		config = &DefaultConfig
	}

	entries, err := AlignTimeline(orders, pharmacistReviews, nurseExecutes, config)
	if err != nil {
		return nil, err
	}

	// 再次处理：检查时间漂移
	for i := range entries {
		// 检查开嘱到审核的时间漂移
		if entries[i].PrescribeTime != nil && entries[i].PharmacistReviewTime != nil {
			drift := entries[i].PharmacistReviewTime.Sub(*entries[i].PrescribeTime)
			if drift < 0 {
				// 审核时间早于开嘱时间（drift为负），检查漂移是否在容差内
				driftAbsMinutes := int(-drift.Minutes())
				if driftAbsMinutes <= config.DriftToleranceMinutes {
					// 漂移在容差内，标记为 unknown（需要人工复核）
					entries[i].Status = "unknown"
				} else {
					// 漂移超出容差，标记为 overtime
					entries[i].Status = "overtime"
				}
			} else if entries[i].Status == "normal" {
				// 正常情况，检查时间差是否过大
				driftMinutes := int(drift.Minutes())
				if driftMinutes > config.DriftToleranceMinutes {
					entries[i].Status = "unknown"
				}
			}
		}

		// 检查审核到执行的超时
		if entries[i].PharmacistReviewTime != nil && entries[i].NurseExecuteTime != nil {
			execAfterReview := entries[i].NurseExecuteTime.After(*entries[i].PharmacistReviewTime)
			if !execAfterReview {
				entries[i].Status = "overtime"
			} else {
				// 正常顺序：审核后再执行
				diff := entries[i].NurseExecuteTime.Sub(*entries[i].PharmacistReviewTime)
				if int(diff.Minutes()) > thresholdMinutes {
					entries[i].Status = "overtime"
				}
			}
		}
	}

	return entries, nil
}

// GetOvertimeEntries 筛选超时条目
func GetOvertimeEntries(entries []types.TimelineEntry) []types.TimelineEntry {
	var overtime []types.TimelineEntry
	for _, e := range entries {
		if e.Status == "overtime" {
			overtime = append(overtime, e)
		}
	}
	return overtime
}

// GetUnknownEntries 筛选状态未知的条目
func GetUnknownEntries(entries []types.TimelineEntry) []types.TimelineEntry {
	var unknown []types.TimelineEntry
	for _, e := range entries {
		if e.Status == "unknown" {
			unknown = append(unknown, e)
		}
	}
	return unknown
}

// ValidateTimeConsistency 验证时间顺序一致性
func ValidateTimeConsistency(entry types.TimelineEntry) error {
	var errors []string

	if entry.PrescribeTime != nil && entry.PharmacistReviewTime != nil {
		if entry.PharmacistReviewTime.Before(*entry.PrescribeTime) {
			errors = append(errors, fmt.Sprintf("订单 %s: 审核时间早于开嘱时间", entry.OrderID))
		}
	}

	if entry.PharmacistReviewTime != nil && entry.NurseExecuteTime != nil {
		if entry.NurseExecuteTime.Before(*entry.PharmacistReviewTime) {
			errors = append(errors, fmt.Sprintf("订单 %s: 执行时间早于审核时间", entry.OrderID))
		}
	}

	if entry.PrescribeTime != nil && entry.NurseExecuteTime != nil {
		if entry.NurseExecuteTime.Before(*entry.PrescribeTime) {
			errors = append(errors, fmt.Sprintf("订单 %s: 执行时间早于开嘱时间", entry.OrderID))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("时间一致性验证失败: %v", errors)
	}

	return nil
}

// ParseAndAlign 解析三个 CSV 文件并对齐时间线
func ParseAndAlign(hisFile, pharmacistFile, pdaFile string, config *TimeAlignConfig) ([]types.TimelineEntry, error) {
	// 解析 HIS CSV
	orders, err := parser.ParseHISCSVToMap(hisFile)
	if err != nil {
		return nil, fmt.Errorf("解析 HIS CSV 失败: %w", err)
	}

	// 解析药师审方 CSV
	pharmacistReviews, err := parser.ParsePharmacistCSVToMap(pharmacistFile)
	if err != nil {
		return nil, fmt.Errorf("解析药师审方 CSV 失败: %w", err)
	}

	// 解析 PDA CSV
	nurseExecutes, err := parser.ParsePDACSVToMap(pdaFile)
	if err != nil {
		return nil, fmt.Errorf("解析 PDA CSV 失败: %w", err)
	}

	// 对齐时间线
	return AlignTimeline(orders, pharmacistReviews, nurseExecutes, config)
}