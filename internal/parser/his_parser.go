package parser

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Order 代表一条 HIS 医嘱
type Order struct {
	OrderID      string
	PatientID    string
	DrugName     string
	PrescribeTime time.Time
	Department   string
}

// ParseHISCSV 解析 HIS 医嘱 CSV 文件
// CSV 格式：order_id,patient_id,drug_name,prescribe_time,department
func ParseHISCSV(filePath string) ([]Order, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开文件 %s: %w", filePath, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("读取 CSV 失败: %w", err)
	}

	if len(records) <= 1 {
		return nil, fmt.Errorf("文件为空或只有表头")
	}

	// 解析表头
	header := records[0]
	colIndex := make(map[string]int)
	for i, col := range header {
		colIndex[strings.TrimSpace(col)] = i
	}

	// 检查必要字段
	required := []string{"order_id", "patient_id", "drug_name", "prescribe_time", "department"}
	for _, field := range required {
		if _, ok := colIndex[field]; !ok {
			return nil, fmt.Errorf("缺少必要字段: %s", field)
		}
	}

	var orders []Order
	for i, record := range records[1:] {
		rowNum := i + 2 // 行号从2开始（1是表头）
		if len(record) < len(header) {
			return nil, fmt.Errorf("第 %d 行字段数不足，期望 %d 个，实际 %d 个", rowNum, len(header), len(record))
		}

		orderID := strings.TrimSpace(record[colIndex["order_id"]])
		patientID := strings.TrimSpace(record[colIndex["patient_id"]])
		drugName := strings.TrimSpace(record[colIndex["drug_name"]])
		prescribeTimeStr := strings.TrimSpace(record[colIndex["prescribe_time"]])
		department := strings.TrimSpace(record[colIndex["department"]])

		if orderID == "" {
			return nil, fmt.Errorf("第 %d 行缺少 order_id", rowNum)
		}

		// 解析时间
		prescribeTime, err := parseTime(prescribeTimeStr)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行时间格式错误: %s - %w", rowNum, prescribeTimeStr, err)
		}

		orders = append(orders, Order{
			OrderID:      orderID,
			PatientID:    patientID,
			DrugName:     drugName,
			PrescribeTime: prescribeTime,
			Department:   department,
		})
	}

	return orders, nil
}

// parseTime 尝试多种时间格式
func parseTime(timeStr string) (time.Time, error) {
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006/01/02 15:04:05",
		"2006/01/02 15:04",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间: %s", timeStr)
}

// ParseTimeToMinutes 将时间差转换为分钟
func ParseTimeToMinutes(t1, t2 time.Time) int {
	diff := t2.Sub(t1)
	return int(diff.Minutes())
}

// ParseHISCSVToMap 将 CSV 解析为 map（方便测试）
func ParseHISCSVToMap(filePath string) (map[string][]Order, error) {
	orders, err := ParseHISCSV(filePath)
	if err != nil {
		return nil, err
	}

	// 按 patient_id 分组
	result := make(map[string][]Order)
	for _, order := range orders {
		result[order.PatientID] = append(result[order.PatientID], order)
	}

	return result, nil
}

// GetCSVHeader 返回示例 CSV 表头
func GetCSVHeader() []string {
	return []string{"order_id", "patient_id", "drug_name", "prescribe_time", "department"}
}

// ValidateCSVFormat 验证 CSV 格式是否正确
func ValidateCSVFormat(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("无法打开文件: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("无法读取表头: %w", err)
	}

	required := []string{"order_id", "patient_id", "drug_name", "prescribe_time", "department"}
	for _, field := range required {
		found := false
		for _, col := range header {
			if strings.TrimSpace(col) == field {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("缺少必要字段: %s", field)
		}
	}

	return nil
}

// CountRecords 统计 CSV 记录数
func CountRecords(filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return 0, err
	}

	// 减去表头
	count := len(records) - 1
	if count < 0 {
		count = 0
	}

	return count, nil
}

// StrToInt 安全字符串转 int
func StrToInt(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}