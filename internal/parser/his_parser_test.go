package parser

import (
	"os"
	"testing"
)

func TestParseHISCSV_Success(t *testing.T) {
	// 创建临时测试文件
	content := `order_id,patient_id,drug_name,prescribe_time,department
ORD001,P001,注射用亚胺培南,2026-05-20 08:30:00,ICU
ORD002,P002,注射用美罗培南,2026-05-20 09:15:00,呼吸内科`

	tmpFile, err := os.CreateTemp("", "test_his_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	orders, err := ParseHISCSV(tmpFile.Name())
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(orders) != 2 {
		t.Fatalf("期望 2 条记录，实际 %d 条", len(orders))
	}

	if orders[0].OrderID != "ORD001" {
		t.Errorf("期望 order_id 为 ORD001，实际为 %s", orders[0].OrderID)
	}

	if orders[0].PatientID != "P001" {
		t.Errorf("期望 patient_id 为 P001，实际为 %s", orders[0].PatientID)
	}

	if orders[0].DrugName != "注射用亚胺培南" {
		t.Errorf("期望 drug_name 为 注射用亚胺培南，实际为 %s", orders[0].DrugName)
	}
}

func TestParseHISCSV_MissingFile(t *testing.T) {
	_, err := ParseHISCSV("nonexistent.csv")
	if err == nil {
		t.Error("期望返回错误，实际返回 nil")
	}
}

func TestParseHISCSV_EmptyFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_his_empty_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString("order_id,patient_id,drug_name,prescribe_time,department\n"); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	_, err = ParseHISCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望返回错误，实际返回 nil（空文件）")
	}
}

func TestParseHISCSV_MissingRequiredField(t *testing.T) {
	content := `order_id,patient_id,drug_name,prescribe_time
ORD001,P001,注射用亚胺培南,2026-05-20 08:30:00`

	tmpFile, err := os.CreateTemp("", "test_his_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	_, err = ParseHISCSV(tmpFile.Name())
	if err == nil {
		t.Error("期望返回错误，实际返回 nil（缺少 department 字段）")
	}
}

func TestValidateCSVFormat(t *testing.T) {
	content := `order_id,patient_id,drug_name,prescribe_time,department
ORD001,P001,注射用亚胺培南,2026-05-20 08:30:00,ICU`

	tmpFile, err := os.CreateTemp("", "test_validate_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	err = ValidateCSVFormat(tmpFile.Name())
	if err != nil {
		t.Errorf("格式验证失败: %v", err)
	}
}

func TestCountRecords(t *testing.T) {
	content := `order_id,patient_id,drug_name,prescribe_time,department
ORD001,P001,注射用亚胺培南,2026-05-20 08:30:00,ICU
ORD002,P002,注射用美罗培南,2026-05-20 09:15:00,呼吸内科`

	tmpFile, err := os.CreateTemp("", "test_count_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	count, err := CountRecords(tmpFile.Name())
	if err != nil {
		t.Fatalf("CountRecords 失败: %v", err)
	}

	if count != 2 {
		t.Errorf("期望 2 条记录，实际 %d 条", count)
	}
}