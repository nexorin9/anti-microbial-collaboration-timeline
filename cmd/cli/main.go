package main

import (
	"flag"
	"fmt"
	"os"

	"anti-microbial-collaboration-timeline/internal/parser"
	"anti-microbial-collaboration-timeline/output"
	"anti-microbial-collaboration-timeline/pkg/types"
)

func main() {
	// Define command line flags
	hisFile := flag.String("his", "", "HIS 医嘱 CSV 文件路径（必需）")
	pharmacistFile := flag.String("pharmacist", "", "药师审方 CSV 文件路径（必需）")
	pdaFile := flag.String("pda", "", "PDA 护士执行 CSV 文件路径（必需）")
	outputFile := flag.String("output", "", "CSV 会签导出文件路径（可选）")
	threshold := flag.Int("threshold", 30, "超时阈值（分钟），默认 30")
	jsonOutput := flag.Bool("json", false, "输出 JSON 格式而非表格")
	verbose := flag.Bool("verbose", false, "详细输出模式")
	help := flag.Bool("help", false, "显示帮助信息")

	flag.Parse()

	if *help {
		printUsage()
		os.Exit(0)
	}

	// Validate required files
	if *hisFile == "" || *pharmacistFile == "" || *pdaFile == "" {
		fmt.Println("错误: 必须指定 --his, --pharmacist, --pda 三个 CSV 文件")
		printUsage()
		os.Exit(1)
	}

	// Check file existence
	if !fileExists(*hisFile) {
		fmt.Printf("错误: HIS 文件不存在: %s\n", *hisFile)
		os.Exit(1)
	}
	if !fileExists(*pharmacistFile) {
		fmt.Printf("错误: 药师审方文件不存在: %s\n", *pharmacistFile)
		os.Exit(1)
	}
	if !fileExists(*pdaFile) {
		fmt.Printf("错误: PDA 文件不存在: %s\n", *pdaFile)
		os.Exit(1)
	}

	if *verbose {
		fmt.Println("特殊级抗菌药物协同时间线分析工具")
		fmt.Printf("HIS 文件: %s\n", *hisFile)
		fmt.Printf("药师审方文件: %s\n", *pharmacistFile)
		fmt.Printf("PDA 文件: %s\n", *pdaFile)
		fmt.Printf("超时阈值: %d 分钟\n", *threshold)
		fmt.Println()
	}

	// Parse CSV files
	orders, err := parser.ParseHISCSV(*hisFile)
	if err != nil {
		fmt.Printf("解析 HIS CSV 失败: %v\n", err)
		os.Exit(1)
	}
	if *verbose {
		fmt.Printf("已解析 HIS 医嘱: %d 条\n", len(orders))
	}

	pharmacistReviews, err := parser.ParsePharmacistCSV(*pharmacistFile)
	if err != nil {
		fmt.Printf("解析药师审方 CSV 失败: %v\n", err)
		os.Exit(1)
	}
	if *verbose {
		fmt.Printf("已解析药师审方记录: %d 条\n", len(pharmacistReviews))
	}

	nurseExecutes, err := parser.ParsePDACSV(*pdaFile)
	if err != nil {
		fmt.Printf("解析 PDA CSV 失败: %v\n", err)
		os.Exit(1)
	}
	if *verbose {
		fmt.Printf("已解析 PDA 执行记录: %d 条\n", len(nurseExecutes))
	}

	// Group by patient_id for alignment
	ordersMap := make(map[string][]parser.Order)
	for _, o := range orders {
		ordersMap[o.PatientID] = append(ordersMap[o.PatientID], o)
	}

	pharmacistMap := make(map[string][]parser.PharmacistReview)
	for _, p := range pharmacistReviews {
		pharmacistMap[p.OrderID] = append(pharmacistMap[p.OrderID], p)
	}

	nurseMap := make(map[string][]parser.NurseExecute)
	for _, n := range nurseExecutes {
		nurseMap[n.OrderID] = append(nurseMap[n.OrderID], n)
	}

	var timelineEntries []types.TimelineEntry
	for patientID, orderList := range ordersMap {
		for _, order := range orderList {
			entry := types.TimelineEntry{
				OrderID:   order.OrderID,
				PatientID: patientID,
				DrugName:  order.DrugName,
				Department: order.Department,
			}
			entry.PrescribeTime = &order.PrescribeTime

			// Get pharmacist review
			if reviews, ok := pharmacistMap[order.OrderID]; ok && len(reviews) > 0 {
				entry.PharmacistReviewTime = &reviews[0].PharmacistReviewTime
			}

			// Get nurse execute
			if execs, ok := nurseMap[order.OrderID]; ok && len(execs) > 0 {
				entry.NurseExecuteTime = &execs[0].NurseExecuteTime
			}

			// Calculate time diff and status
			entry = calculateEntryStatus(entry, *threshold)
			timelineEntries = append(timelineEntries, entry)
		}
	}

	if *verbose {
		fmt.Printf("时间线对齐完成: %d 条记录\n", len(timelineEntries))
		fmt.Println()
	}

	// Output results
	if *jsonOutput {
		jsonData, err := output.RenderJSON(timelineEntries)
		if err != nil {
			fmt.Printf("JSON 输出失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(jsonData)
	} else {
		output.RenderTable(timelineEntries, *threshold)
	}

	// Export CSV if requested
	if *outputFile != "" {
		if err := output.ExportCSV(timelineEntries, *outputFile, *threshold); err != nil {
			fmt.Printf("CSV 导出失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("会签 CSV 已导出: %s\n", *outputFile)
	}
}

func calculateEntryStatus(entry types.TimelineEntry, thresholdMinutes int) types.TimelineEntry {
	if entry.PharmacistReviewTime == nil || entry.NurseExecuteTime == nil {
		entry.Status = "unknown"
		entry.TimeDiffMinutes = 0
		return entry
	}

	// Check time sequence: nurse execute should be after pharmacist review
	if entry.NurseExecuteTime.Before(*entry.PharmacistReviewTime) {
		entry.Status = "overtime"
		entry.TimeDiffMinutes = int(entry.PharmacistReviewTime.Sub(*entry.NurseExecuteTime).Minutes())
		return entry
	}

	// Calculate diff
	diff := entry.NurseExecuteTime.Sub(*entry.PharmacistReviewTime)
	entry.TimeDiffMinutes = int(diff.Minutes())

	if entry.TimeDiffMinutes >= thresholdMinutes {
		entry.Status = "overtime"
	} else {
		entry.Status = "normal"
	}

	return entry
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func printUsage() {
	fmt.Println("特殊级抗菌药物协同时间线分析工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  anti-microbial-collaboration-timeline --his <文件> --pharmacist <文件> --pda <文件> [选项]")
	fmt.Println()
	fmt.Println("必需参数:")
	fmt.Println("  --his <文件>          HIS 医嘱 CSV 文件路径")
	fmt.Println("  --pharmacist <文件>   药师审方 CSV 文件路径")
	fmt.Println("  --pda <文件>          PDA 护士执行 CSV 文件路径")
	fmt.Println()
	fmt.Println("可选参数:")
	fmt.Println("  --output <文件>       CSV 会签导出文件路径")
	fmt.Println("  --threshold <分钟>   超时阈值（默认 30 分钟）")
	fmt.Println("  --json                输出 JSON 格式而非表格")
	fmt.Println("  --verbose             详细输出模式")
	fmt.Println("  --help                显示帮助信息")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  anti-microbial-collaboration-timeline \\")
	fmt.Println("    --his data/sample_his.csv \\")
	fmt.Println("    --pharmacist data/sample_pharmacist.csv \\")
	fmt.Println("    --pda data/sample_pda.csv \\")
	fmt.Println("    --threshold 30 \\")
	fmt.Println("    --output signoff.csv")
}