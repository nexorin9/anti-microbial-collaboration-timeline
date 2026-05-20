# Anti-Microbial Collaboration Timeline Tracker

## Project Overview

Tracks the three-node timeline of specialist-grade anti-microbial drugs: **Doctor Prescribes → Pharmacist Reviews → Nurse Executes**, automatically flags overdue cases, and outputs a joint-signature ledger.

## Target Users

- **Clinical Pharmacist**: Daily tracking of specialist-grade anti-microbial drug review status
- **Head Nurse**: Traces collaboration bottlenecks and optimizes scheduling

## Core Features

- Three-system CSV data parsing (HIS Orders, Pharmacist Review System, PDA Mobile Nursing)
- Three-node time-sequence alignment engine (handles ±5 minute time drift tolerance)
- Overdue judgment and red-flagging output
- CSV joint-signature export (for department archival)

## Quick Start

### Installation

```bash
# Clone the project
git clone <repo-url>
cd anti-microbial-collaboration-timeline

# Install Go dependencies
go mod tidy

# Install Python dependencies
pip install -r engine/requirements.txt
```

### Usage

```bash
# Run the CLI
go run cmd/cli/main.go \
  --his data/sample_his.csv \
  --pharmacist data/sample_pharmacist.csv \
  --pda data/sample_pda.csv \
  --threshold 30
```

## Data Format

Minimum data contract fields:

| Field | Description |
|-------|-------------|
| order_id | Order ID |
| patient_id | Patient ID (de-identified) |
| drug_name | Drug Name |
| prescribe_time | Prescription Time |
| pharmacist_review_time | Pharmacist Review Time |
| nurse_execute_time | Nurse Execute Time |
| department | Department |
| threshold_minutes | Threshold Minutes |

## Project Structure

```
anti-microbial-collaboration-timeline/
├── cmd/cli/main.go          # CLI entry point
├── pkg/types/               # Data models
├── internal/
│   ├── parser/              # CSV parser
│   └── aligner/             # Time-sequence alignment engine
├── engine/                  # Python rule engine
├── output/                  # Renderer
├── data/                    # Sample data
└── config/                  # Configuration files
```

## Acceptance Story

Input 10 de-identified orders (including 3 overdue), the system outputs within 5 seconds:

```
Overdue cases: 3, longest wait: 42 minutes (threshold: 30 minutes)
```

The head nurse can export the joint-signature CSV after confirmation.

## Tech Stack

- **Golang**: Time-sequence data processing, CSV parsing, alignment algorithm, CLI output
- **Python**: Rule engine (threshold judgment, overdue flagging)

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
