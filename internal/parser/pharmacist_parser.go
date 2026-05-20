package parser

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"
)

// PharmacistReview 代表药师审方记录
type PharmacistReview struct {
	OrderID              string
	PharmacistReviewTime time.Time
}

// ParsePharmacistCSV 解析药师审方系统 CSV 文件
// CSV 格式：order_id,pharmacist_review_time
func ParsePharmacistCSV(filePath string) ([]PharmacistReview, error) {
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
	required := []string{"order_id", "pharmacist_review_time"}
	for _, field := range required {
		if _, ok := colIndex[field]; !ok {
			return nil, fmt.Errorf("缺少必要字段: %s", field)
		}
	}

	var reviews []PharmacistReview
	for i, record := range records[1:] {
		rowNum := i + 2
		if len(record) < len(header) {
			return nil, fmt.Errorf("第 %d 行字段数不足，期望 %d 个，实际 %d 个", rowNum, len(header), len(record))
		}

		orderID := strings.TrimSpace(record[colIndex["order_id"]])
		reviewTimeStr := strings.TrimSpace(record[colIndex["pharmacist_review_time"]])

		if orderID == "" {
			return nil, fmt.Errorf("第 %d 行缺少 order_id", rowNum)
		}

		reviewTime, err := parseTime(reviewTimeStr)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行时间格式错误: %s - %w", rowNum, reviewTimeStr, err)
		}

		reviews = append(reviews, PharmacistReview{
			OrderID:              orderID,
			PharmacistReviewTime: reviewTime,
		})
	}

	return reviews, nil
}

// ParsePharmacistCSVToMap 将 CSV 解析为 map（方便测试）
func ParsePharmacistCSVToMap(filePath string) (map[string][]PharmacistReview, error) {
	reviews, err := ParsePharmacistCSV(filePath)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]PharmacistReview)
	for _, review := range reviews {
		result[review.OrderID] = append(result[review.OrderID], review)
	}

	return result, nil
}

// GetPharmacistCSVHeader 返回示例 CSV 表头
func GetPharmacistCSVHeader() []string {
	return []string{"order_id", "pharmacist_review_time"}
}

// ValidatePharmacistCSVFormat 验证 CSV 格式是否正确
func ValidatePharmacistCSVFormat(filePath string) error {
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

	required := []string{"order_id", "pharmacist_review_time"}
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

// CountPharmacistRecords 统计 CSV 记录数
func CountPharmacistRecords(filePath string) (int, error) {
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

	count := len(records) - 1
	if count < 0 {
		count = 0
	}

	return count, nil
}