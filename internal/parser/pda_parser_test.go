package parser

import (
	"os"
	"testing"
	"time"
)

func TestParsePDACSV(t *testing.T) {
	content := `order_id,nurse_execute_time
ORD001,2026-05-20 08:45:00
ORD002,2026-05-20 09:30:00
ORD003,2026-05-20 10:15:00`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	executes, err := ParsePDACSV(tmpFile.Name())
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if len(executes) != 3 {
		t.Errorf("期望 3 条记录，实际 %d 条", len(executes))
	}

	if executes[0].OrderID != "ORD001" {
		t.Errorf("期望 ORD001，实际 %s", executes[0].OrderID)
	}

	expectedTime := time.Date(2026, 5, 20, 8, 45, 0, 0, time.UTC)
	if executes[0].NurseExecuteTime.Unix() != expectedTime.Unix() {
		t.Errorf("时间不匹配: 期望 %v，实际 %v", expectedTime, executes[0].NurseExecuteTime)
	}
}

func TestParsePDACSV_MissingOrderID(t *testing.T) {
	content := `order_id,nurse_execute_time
,2026-05-20 08:45:00`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePDACSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePDACSV_InvalidTimeFormat(t *testing.T) {
	content := `order_id,nurse_execute_time
ORD001,invalid-time`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePDACSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePDACSV_EmptyFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString("order_id,nurse_execute_time")
	tmpFile.Close()

	_, err = ParsePDACSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePDACSV_OnlyHeader(t *testing.T) {
	content := `order_id,nurse_execute_time`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePDACSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePDACSV_FieldsInsufficient(t *testing.T) {
	content := `order_id,nurse_execute_time
ORD001`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	_, err = ParsePDACSV(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestParsePDACSVToMap(t *testing.T) {
	content := `order_id,nurse_execute_time
ORD001,2026-05-20 08:45:00
ORD002,2026-05-20 09:30:00
ORD001,2026-05-20 10:15:00`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	result, err := ParsePDACSVToMap(tmpFile.Name())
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

func TestValidatePDACSVFormat(t *testing.T) {
	content := `order_id,nurse_execute_time
ORD001,2026-05-20 08:45:00`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	err = ValidatePDACSVFormat(tmpFile.Name())
	if err != nil {
		t.Errorf("格式验证失败: %v", err)
	}
}

func TestValidatePDACSVFormat_MissingField(t *testing.T) {
	content := `order_id,wrong_field
ORD001,2026-05-20 08:45:00`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	err = ValidatePDACSVFormat(tmpFile.Name())
	if err == nil {
		t.Error("期望错误，实际返回 nil")
	}
}

func TestCountPDARecords(t *testing.T) {
	content := `order_id,nurse_execute_time
ORD001,2026-05-20 08:45:00
ORD002,2026-05-20 09:30:00
ORD003,2026-05-20 10:15:00`

	tmpFile, err := os.CreateTemp("", "test_pda_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(content)
	tmpFile.Close()

	count, err := CountPDARecords(tmpFile.Name())
	if err != nil {
		t.Fatalf("统计失败: %v", err)
	}

	if count != 3 {
		t.Errorf("期望 3 条记录，实际 %d 条", count)
	}
}

func TestGetPDACSVHeader(t *testing.T) {
	header := GetPDACSVHeader()
	if len(header) != 2 {
		t.Errorf("期望 2 列，实际 %d 列", len(header))
	}
	if header[0] != "order_id" || header[1] != "nurse_execute_time" {
		t.Errorf("表头不匹配: %v", header)
	}
}