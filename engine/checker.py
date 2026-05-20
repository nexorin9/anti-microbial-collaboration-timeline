"""
Python 规则引擎 - 阈值判断模块
读取 timeline JSON，判断审核→执行时差是否超过 threshold_minutes，输出超时标记
"""

import json
import sys
from dataclasses import dataclass
from typing import List, Optional


@dataclass
class TimelineEntry:
    """时间线条目"""
    order_id: str
    patient_id: str
    drug_name: str
    department: str
    prescribe_time: Optional[str]
    pharmacist_review_time: Optional[str]
    nurse_execute_time: Optional[str]
    time_diff_minutes: Optional[float]
    status: str  # "normal", "overtime", "unknown"


def check_threshold(entry: TimelineEntry, threshold_minutes: int) -> TimelineEntry:
    """
    检查时间线条目是否超时

    Args:
        entry: 时间线条目
        threshold_minutes: 阈值（分钟）

    Returns:
        更新 status 字段的时间线条目
    """
    # time_diff_minutes 为 None 时，状态保持 unknown
    if entry.time_diff_minutes is None:
        entry.status = "unknown"
        return entry

    # 基于 time_diff_minutes 判定是否超时
    if entry.time_diff_minutes > threshold_minutes:
        entry.status = "overtime"
    else:
        entry.status = "normal"

    return entry


def check_threshold_from_json(json_str: str, threshold_minutes: int = 30) -> List[dict]:
    """
    从 JSON 字符串读取时间线数据，检查超时，返回结果

    Args:
        json_str: JSON 格式的时间线数据
        threshold_minutes: 超时阈值（分钟），默认 30

    Returns:
        超时条目列表
    """
    try:
        data = json.loads(json_str)
    except json.JSONDecodeError as e:
        print(f"JSON 解析错误: {e}", file=sys.stderr)
        return []

    if not isinstance(data, list):
        print("错误: 输入数据必须是 JSON 数组", file=sys.stderr)
        return []

    results = []
    for item in data:
        entry = TimelineEntry(
            order_id=item.get("order_id", ""),
            patient_id=item.get("patient_id", ""),
            drug_name=item.get("drug_name", ""),
            department=item.get("department", ""),
            prescribe_time=item.get("prescribe_time"),
            pharmacist_review_time=item.get("pharmacist_review_time"),
            nurse_execute_time=item.get("nurse_execute_time"),
            time_diff_minutes=item.get("time_diff_minutes"),
            status=item.get("status", "unknown")
        )

        checked = check_threshold(entry, threshold_minutes)

        results.append({
            "order_id": checked.order_id,
            "patient_id": checked.patient_id,
            "drug_name": checked.drug_name,
            "department": checked.department,
            "prescribe_time": checked.prescribe_time,
            "pharmacist_review_time": checked.pharmacist_review_time,
            "nurse_execute_time": checked.nurse_execute_time,
            "time_diff_minutes": checked.time_diff_minutes,
            "status": checked.status
        })

    return results


def get_overtime_entries(entries: List[dict]) -> List[dict]:
    """获取超时条目列表"""
    return [e for e in entries if e.get("status") == "overtime"]


def get_unknown_entries(entries: List[dict]) -> List[dict]:
    """获取状态未知的条目列表"""
    return [e for e in entries if e.get("status") == "unknown"]


def main():
    """命令行入口"""
    import argparse

    parser = argparse.ArgumentParser(description="检查时间线是否超时")
    parser.add_argument("--input", "-i", required=True, help="输入 JSON 文件路径")
    parser.add_argument("--threshold", "-t", type=int, default=30, help="超时阈值（分钟），默认 30")
    parser.add_argument("--output", "-o", help="输出 JSON 文件路径")

    args = parser.parse_args()

    try:
        with open(args.input, "r", encoding="utf-8") as f:
            json_str = f.read()
    except FileNotFoundError:
        print(f"文件未找到: {args.input}", file=sys.stderr)
        sys.exit(1)
    except IOError as e:
        print(f"读取文件错误: {e}", file=sys.stderr)
        sys.exit(1)

    results = check_threshold_from_json(json_str, args.threshold)

    # 统计超时条目
    overtime_entries = get_overtime_entries(results)
    unknown_entries = get_unknown_entries(results)

    print(f"共检查 {len(results)} 条记录")
    print(f"超时病例 {len(overtime_entries)} 条")
    print(f"状态未知 {len(unknown_entries)} 条")

    if overtime_entries:
        print("\n超时病例详情:")
        for entry in overtime_entries:
            diff = entry.get("time_diff_minutes", 0)
            print(f"  - {entry['order_id']}: {entry['drug_name']}, "
                  f"间隔 {diff:.0f} 分钟 (阈值 {args.threshold} 分钟)")

    if args.output:
        output_data = {
            "total": len(results),
            "overtime_count": len(overtime_entries),
            "unknown_count": len(unknown_entries),
            "threshold_minutes": args.threshold,
            "overtime_entries": overtime_entries,
            "all_entries": results
        }
        with open(args.output, "w", encoding="utf-8") as f:
            json.dump(output_data, f, ensure_ascii=False, indent=2)
        print(f"\n结果已保存到: {args.output}")

    return results


if __name__ == "__main__":
    main()