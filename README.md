# 抗菌药物协同时间线追踪器

## 项目概述

追踪特殊级抗菌药物从**医生开嘱 → 药师审核 → 护士执行**三节点时间线，自动标红超时病例，输出会签台账。

## 目标岗位

- **临床药师**：每日追踪特殊级抗菌药物审核情况
- **护士长**：追溯协同瓶颈，优化排班

## 核心功能

- 三系统 CSV 数据解析（HIS 医嘱、药师审方系统、PDA 移动护理）
- 三节点时序关联引擎（处理 ±5 分钟时间漂移容差）
- 超时判定与标红输出
- CSV 会签导出（供科室存档归档）

## 快速开始

### 安装

```bash
# 克隆项目
git clone <repo-url>
cd anti-microbial-collaboration-timeline

# 安装 Go 依赖
go mod tidy

# 安装 Python 依赖
pip install -r engine/requirements.txt
```

### 使用方法

```bash
# 运行 CLI
go run cmd/cli/main.go \
  --his data/sample_his.csv \
  --pharmacist data/sample_pharmacist.csv \
  --pda data/sample_pda.csv \
  --threshold 30
```

## 数据格式

最小数据契约字段：

| 字段 | 说明 |
|------|------|
| order_id | 医嘱编号 |
| patient_id | 患者ID（脱敏） |
| drug_name | 药品名称 |
| prescribe_time | 开嘱时间 |
| pharmacist_review_time | 药师审核时间 |
| nurse_execute_time | 护士执行时间 |
| department | 科室 |
| threshold_minutes | 阈值分钟数 |

## 项目结构

```
anti-microbial-collaboration-timeline/
├── cmd/cli/main.go          # CLI 入口
├── pkg/types/               # 数据模型
├── internal/
│   ├── parser/              # CSV 解析器
│   └── aligner/             # 时序关联引擎
├── engine/                  # Python 规则引擎
├── output/                  # 渲染器
├── data/                    # 样例数据
└── config/                  # 配置文件
```

## 验收故事

输入 10 条脱敏医嘱（含 3 条超时），系统 5 秒内输出：

```
超时病例 3 条，最长等待 42 分钟（阈值 30 分钟）
```

护士长确认后可导出会签 CSV。

## 技术栈

- **Golang**：时序数据处理、CSV 解析、关联算法、CLI 输出
- **Python**：规则引擎（阈值判定、超时标记）

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |