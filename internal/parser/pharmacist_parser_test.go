package parser

import (
	"os"
	"testing"
	"time"
)

func TestParsePharmacistCSV(t *testing.T) {
	// 创建临时测试文件
	content := `order_id,pharmacist_review_time
ORD001,2026-05-20 08:30:00
ORD002,2026-05-20 09:15:00
ORD003,2026-05-20 10:00:00`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	reviews, err := ParsePharmacistCSV(tmpFile.Name())
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(reviews) != 3 {
		t.Errorf("期望 3 条记录，实际 %d 条", len(reviews))
	}

	if reviews[0].OrderID != "ORD001" {
		t.Errorf("期望 ORD001，实际 %s", reviews[0].OrderID)
	}

	expectedTime := time.Date(2026, 5, 20, 8, 30, 0, 0, time.UTC)
	if reviews[0].PharmacistReviewTime.Unix() != expectedTime.Unix() {
		t.Errorf("时间不匹配: 期望 %v，实际 %v", expectedTime, reviews[0].PharmacistReviewTime)
	}
}

func TestParsePharmacistCSV_MissingOrderID(t *testing.T) {
	content := `order_id,pharmacist_review_time
,2026-05-20 08:30:00`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePharmacistCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePharmacistCSV_InvalidTimeFormat(t *testing.T) {
	content := `order_id,pharmacist_review_time
ORD001,invalid-time`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePharmacistCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePharmacistCSV_EmptyFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	// 只写入表头
	tmpFile.WriteString("order_id,pharmacist_review_time")
	tmpFile.Close()

	_, err = ParsePharmacistCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePharmacistCSV_OnlyHeader(t *testing.T) {
	content := `order_id,pharmacist_review_time`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePharmacistCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePharmacistCSV_FieldsInsufficient(t *testing.T) {
	content := `order_id,pharmacist_review_time
ORD001`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePharmacistCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePharmacistCSVToMap(t *testing.T) {
	content := `order_id,pharmacist_review_time
ORD001,2026-05-20 08:30:00
ORD002,2026-05-20 09:15:00
ORD001,2026-05-20 10:00:00`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	result, err := ParsePharmacistCSVToMap(tmpFile.Name())
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(result["ORD001"]) != 2 {
		t.Errorf("期望 ORD001 有 2 条记录，实际 %d 条", len(result["ORD001"]))
	}

	if len(result["ORD002"]) != 1 {
		t.Errorf("期望 ORD002 有 1 条记录，实际 %d 条", len(result["ORD002"]))
	}
}

func TestValidatePharmacistCSVFormat(t *testing.T) {
	content := `order_id,pharmacist_review_time
ORD001,2026-05-20 08:30:00`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	err = ValidatePharmacistCSVFormat(tmpFile.Name())
	if err != nil {
		t.Errorf("格式验证失败: %v", err)
	}
}

func TestValidatePharmacistCSVFormat_MissingField(t *testing.T) {
	content := `order_id,wrong_field
ORD001,2026-05-20 08:30:00`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	err = ValidatePharmacistCSVFormat(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestCountPharmacistRecords(t *testing.T) {
	content := `order_id,pharmacist_review_time
ORD001,2026-05-20 08:30:00
ORD002,2026-05-20 09:15:00
ORD003,2026-05-20 10:00:00`

	tmpFile, err := os.CreateTemp("", "test_pharmacist_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	count, err := CountPharmacistRecords(tmpFile.Name())
	if err != nil {
		t.Fatalf("统计失败: %v", err)
	}

	if count != 3 {
		t.Errorf("期望 3 条记录，实际 %d 条", count)
	}
}

func TestGetPharmacistCSVHeader(t *testing.T) {
	header := GetPharmacistCSVHeader()
	if len(header) != 2 {
		t.Errorf("期望 2 列，实际 %d 列", len(header))
	}
	if header[0] != "order_id" || header[1] != "pharmacist_review_time" {
		t.Errorf("表头不匹配: %v", header)
	}
}