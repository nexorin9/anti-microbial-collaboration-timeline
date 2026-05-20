"""
Python 规则引擎 - 单元测试
"""

import json
import sys
import os

# 添加 engine 目录到路径
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from checker import (
    check_threshold,
    check_threshold_from_json,
    get_overtime_entries,
    get_unknown_entries,
    TimelineEntry
)


def test_normal_status():
    """测试正常状态判定"""
    entry = TimelineEntry(
        order_id="ORD001",
        patient_id="P001",
        drug_name="头孢唑林",
        department="内科",
        prescribe_time="2026-05-21 08:00:00",
        pharmacist_review_time="2026-05-21 08:15:00",
        nurse_execute_time="2026-05-21 08:30:00",
        time_diff_minutes=15.0,
        status="unknown"
    )
    result = check_threshold(entry, 30)
    assert result.status == "normal", f"Expected 'normal', got '{result.status}'"
    print("test_normal_status PASSED")


def test_overtime_status():
    """测试超时状态判定"""
    entry = TimelineEntry(
        order_id="ORD002",
        patient_id="P002",
        drug_name="阿莫西林",
        department="外科",
        prescribe_time="2026-05-21 08:00:00",
        pharmacist_review_time="2026-05-21 08:15:00",
        nurse_execute_time="2026-05-21 09:00:00",
        time_diff_minutes=45.0,
        status="unknown"
    )
    result = check_threshold(entry, 30)
    assert result.status == "overtime", f"Expected 'overtime', got '{result.status}'"
    print("test_overtime_status PASSED")


def test_boundary_case():
    """测试边界情况 - 刚好等于阈值"""
    entry = TimelineEntry(
        order_id="ORD003",
        patient_id="P003",
        drug_name="万古霉素",
        department="ICU",
        prescribe_time="2026-05-21 08:00:00",
        pharmacist_review_time="2026-05-21 08:10:00",
        nurse_execute_time="2026-05-21 08:40:00",
        time_diff_minutes=30.0,
        status="unknown"
    )
    # 30分钟刚好等于阈值，30 > 30 为 False，故为 normal
    result = check_threshold(entry, 30)
    assert result.status == "normal", f"Expected 'normal' for boundary case (30 == 30), got '{result.status}'"
    print("test_boundary_case PASSED")


def test_unknown_time_diff():
    """测试 time_diff_minutes 为 None 的情况"""
    entry = TimelineEntry(
        order_id="ORD004",
        patient_id="P004",
        drug_name="美罗培南",
        department="内科",
        prescribe_time="2026-05-21 08:00:00",
        pharmacist_review_time="2026-05-21 08:15:00",
        nurse_execute_time=None,
        time_diff_minutes=None,
        status="unknown"
    )
    result = check_threshold(entry, 30)
    assert result.status == "unknown", f"Expected 'unknown', got '{result.status}'"
    print("test_unknown_time_diff PASSED")


def test_already_unknown_status():
    """测试状态已是 unknown 的情况 - 但有有效 time_diff_minutes"""
    entry = TimelineEntry(
        order_id="ORD005",
        patient_id="P005",
        drug_name="头孢曲松",
        department="外科",
        prescribe_time="2026-05-21 08:00:00",
        pharmacist_review_time=None,
        nurse_execute_time=None,
        time_diff_minutes=10.0,
        status="unknown"
    )
    # 有有效 time_diff_minutes=10.0，应重新判定为 normal
    result = check_threshold(entry, 30)
    assert result.status == "normal", f"Expected 'normal' (re-evaluated), got '{result.status}'"
    print("test_already_unknown_status PASSED")


def test_check_threshold_from_json():
    """测试从 JSON 字符串读取并检查"""
    json_str = json.dumps([
        {
            "order_id": "ORD001",
            "patient_id": "P001",
            "drug_name": "头孢唑林",
            "department": "内科",
            "prescribe_time": "2026-05-21 08:00:00",
            "pharmacist_review_time": "2026-05-21 08:15:00",
            "nurse_execute_time": "2026-05-21 08:30:00",
            "time_diff_minutes": 15.0,
            "status": "unknown"
        },
        {
            "order_id": "ORD002",
            "patient_id": "P002",
            "drug_name": "阿莫西林",
            "department": "外科",
            "prescribe_time": "2026-05-21 08:00:00",
            "pharmacist_review_time": "2026-05-21 08:15:00",
            "nurse_execute_time": "2026-05-21 09:00:00",
            "time_diff_minutes": 45.0,
            "status": "unknown"
        }
    ])

    results = check_threshold_from_json(json_str, 30)

    assert len(results) == 2, f"Expected 2 results, got {len(results)}"
    assert results[0]["status"] == "normal", f"ORD001 should be normal, got {results[0]['status']}"
    assert results[1]["status"] == "overtime", f"ORD002 should be overtime, got {results[1]['status']}"
    print("test_check_threshold_from_json PASSED")


def test_get_overtime_entries():
    """测试获取超时条目"""
    entries = [
        {"order_id": "ORD001", "status": "normal"},
        {"order_id": "ORD002", "status": "overtime"},
        {"order_id": "ORD003", "status": "overtime"},
        {"order_id": "ORD004", "status": "unknown"},
    ]
    overtime = get_overtime_entries(entries)
    assert len(overtime) == 2, f"Expected 2 overtime entries, got {len(overtime)}"
    assert overtime[0]["order_id"] == "ORD002"
    assert overtime[1]["order_id"] == "ORD003"
    print("test_get_overtime_entries PASSED")


def test_get_unknown_entries():
    """测试获取状态未知的条目"""
    entries = [
        {"order_id": "ORD001", "status": "normal"},
        {"order_id": "ORD002", "status": "overtime"},
        {"order_id": "ORD003", "status": "unknown"},
        {"order_id": "ORD004", "status": "unknown"},
    ]
    unknown = get_unknown_entries(entries)
    assert len(unknown) == 2, f"Expected 2 unknown entries, got {len(unknown)}"
    assert unknown[0]["order_id"] == "ORD003"
    assert unknown[1]["order_id"] == "ORD004"
    print("test_get_unknown_entries PASSED")


def main():
    """运行所有测试"""
    print("=" * 50)
    print("Running Python Rule Engine Tests")
    print("=" * 50)

    tests = [
        test_normal_status,
        test_overtime_status,
        test_boundary_case,
        test_unknown_time_diff,
        test_already_unknown_status,
        test_check_threshold_from_json,
        test_get_overtime_entries,
        test_get_unknown_entries,
    ]

    passed = 0
    failed = 0

    for test in tests:
        try:
            test()
            passed += 1
        except AssertionError as e:
            print(f"FAILED: {test.__name__}: {e}")
            failed += 1
        except Exception as e:
            print(f"ERROR: {test.__name__}: {e}")
            failed += 1

    print("=" * 50)
    print(f"Results: {passed} passed, {failed} failed")
    print("=" * 50)

    return failed == 0


if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)