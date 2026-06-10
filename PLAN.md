You are a senior Go backend engineer. Build a complete, production-quality solution for the following coding challenge.

I need you to create a GitHub-ready repository for a CLI application named **Ad Performance Aggregator**.

## Challenge

Build a console application that processes a large CSV file named `ad_data.csv` containing advertising performance records. The CSV file is large, approximately 1GB, so the solution must be memory-efficient and must not load the whole file into memory.

The application must aggregate advertising data by `campaign_id` and generate two output CSV files:

1. `top10_ctr.csv`
2. `top10_cpa.csv`

## Input CSV Schema

The input file has this header:

```csv
campaign_id,date,impressions,clicks,spend,conversions
```

Columns:

* `campaign_id`: string
* `date`: string in `YYYY-MM-DD` format
* `impressions`: integer
* `clicks`: integer
* `spend`: float
* `conversions`: integer

Example input:

```csv
campaign_id,date,impressions,clicks,spend,conversions
CMP001,2025-01-01,12000,300,45.50,12
CMP002,2025-01-01,8000,120,28.00,4
CMP001,2025-01-02,14000,340,48.20,15
CMP003,2025-01-01,5000,60,15.00,3
CMP002,2025-01-02,8500,150,31.00,5
```

## Required Aggregation

Group rows by `campaign_id`.

For each campaign, compute:

```text
total_impressions
total_clicks
total_spend
total_conversions
CTR = total_clicks / total_impressions
CPA = total_spend / total_conversions
```

Rules:

* If `total_impressions = 0`, CTR must be `0`.
* If `total_conversions = 0`, CPA must be empty/null.
* Campaigns with zero conversions must be excluded from `top10_cpa.csv`.

## Output Files

Generate both output files inside the output directory provided by CLI.

Both output files must have this exact header:

```csv
campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA
```

### File 1: `top10_ctr.csv`

Contains top 10 campaigns with the highest CTR.

Sorting rules:

1. Sort by CTR descending.
2. If CTR is equal, sort by `campaign_id` ascending.

Formatting:

* `total_impressions`: integer
* `total_clicks`: integer
* `total_spend`: 2 decimal places
* `total_conversions`: integer
* `CTR`: 4 decimal places
* `CPA`: 2 decimal places, or empty if conversions = 0

Example output row:

```csv
CMP042,125000,6250,12500.50,625,0.0500,20.00
```

### File 2: `top10_cpa.csv`

Contains top 10 campaigns with the lowest CPA.

Rules:

* Exclude campaigns where `total_conversions = 0`.

Sorting rules:

1. Sort by CPA ascending.
2. If CPA is equal, sort by `campaign_id` ascending.

Formatting:

* `total_impressions`: integer
* `total_clicks`: integer
* `total_spend`: 2 decimal places
* `total_conversions`: integer
* `CTR`: 4 decimal places
* `CPA`: 2 decimal places

Example output row:

```csv
CMP007,450000,13500,13500.00,1350,0.0300,10.00
```

## Technology

Use **Go**.

Use Go standard library only unless absolutely necessary.

Recommended standard packages:

```text
encoding/csv
flag
fmt
io
log
os
path/filepath
runtime
sort
strconv
strings
time
```

## CLI Requirements

The application must run like this:

```bash
go run ./cmd/aggregator --input ad_data.csv --output results/
```

Or after build:

```bash
go build -o aggregator ./cmd/aggregator
./aggregator --input ad_data.csv --output results/
```

Required arguments:

```text
--input   Path to input CSV file
--output  Path to output directory
```

Optional arguments:

```text
--strict  Stop on malformed row instead of skipping it
--limit   Process only first N data rows, useful for quick testing
```

Examples:

```bash
./aggregator --input ad_data.csv --output results/
./aggregator --input testdata/sample.csv --output results/ --limit 1000
./aggregator --input testdata/sample.csv --output results/ --strict
```

## Performance Requirements

The input file is around 1GB.

The implementation must:

* Read the CSV file in streaming mode.
* Never use `ReadAll()`.
* Never store all raw rows in memory.
* Aggregate directly into a map keyed by `campaign_id`.
* Store only aggregated campaign data.
* Sort only aggregated campaign results.
* Use memory proportional to the number of unique campaigns, not the number of rows.

Expected complexity:

```text
Time: O(N + C log C)
Memory: O(C)
```

Where:

```text
N = number of CSV rows
C = number of unique campaigns
```

## Error Handling

Handle these cases cleanly:

1. Input file does not exist.
2. Output directory does not exist.
3. CSV header is missing or invalid.
4. Row has fewer or more columns than expected.
5. Numeric fields cannot be parsed.
6. `impressions = 0`.
7. `conversions = 0`.
8. Empty `campaign_id`.

Default behavior:

* Skip malformed rows.
* Count skipped rows.
* Print final summary.

If `--strict` is enabled:

* Stop immediately on the first malformed row.
* Return a non-zero exit code.

At the end of execution, print:

```text
Rows processed:
Rows skipped:
Unique campaigns:
Processing time:
Memory usage:
Output directory:
```

## Data Structure

Use this structure or an equivalent one:

```go
type CampaignAgg struct {
    CampaignID       string
    TotalImpressions int64
    TotalClicks      int64
    TotalSpend       float64
    TotalConversions int64
}
```

Use a map like this:

```go
map[string]*CampaignAgg
```

## Repository Structure

Create the project with this structure:

```text
ad-performance-aggregator/
├── cmd/
│   └── aggregator/
│       └── main.go
├── internal/
│   ├── aggregator/
│   │   ├── aggregator.go
│   │   └── aggregator_test.go
│   └── csvio/
│       ├── writer.go
│       └── writer_test.go
├── testdata/
│   └── sample.csv
├── results/
│   ├── top10_ctr.csv
│   └── top10_cpa.csv
├── benchmark/
│   └── benchmark.log
├── README.md
├── PLAN.md
├── PROMPTS.md
├── Dockerfile
├── go.mod
└── .gitignore
```

If this structure becomes too complex, simplify it while keeping code clean, testable, and easy to review.

## Implementation Steps

### Step 1 — Initialize project

Create:

```text
go.mod
.gitignore
README.md
PLAN.md
PROMPTS.md
testdata/sample.csv
```

`.gitignore` must exclude:

```text
ad_data.csv
ad_data.csv.zip
*.log
tmp/
```

Do not commit the 1GB input CSV file.

### Step 2 — Implement CLI

In `cmd/aggregator/main.go`:

* Parse `--input`.
* Parse `--output`.
* Parse optional `--strict`.
* Parse optional `--limit`.
* Validate required arguments.
* Call the aggregation service.
* Print execution summary.

### Step 3 — Implement CSV streaming reader

Use `encoding/csv`.

Requirements:

* Do not use `ReadAll()`.
* Read header first.
* Validate header.
* Process each record one by one.
* For malformed rows, either skip or stop depending on `--strict`.

### Step 4 — Implement aggregation

For each valid row:

* Parse `campaign_id`.
* Parse `impressions` as `int64`.
* Parse `clicks` as `int64`.
* Parse `spend` as `float64`.
* Parse `conversions` as `int64`.
* Update the aggregate map.

Pseudo:

```text
for each row:
    campaign = row.campaign_id
    if campaign does not exist:
        create aggregate
    aggregate.total_impressions += impressions
    aggregate.total_clicks += clicks
    aggregate.total_spend += spend
    aggregate.total_conversions += conversions
```

### Step 5 — Implement metrics

Create helper functions:

```go
func CTR(clicks int64, impressions int64) float64
func CPA(spend float64, conversions int64) *float64
```

Rules:

```text
CTR = 0 if impressions = 0
CPA = nil if conversions = 0
```

### Step 6 — Implement sorting

For `top10_ctr.csv`:

```text
Sort by CTR descending.
Tie-break by campaign_id ascending.
Take first 10.
```

For `top10_cpa.csv`:

```text
Filter campaigns with total_conversions > 0.
Sort by CPA ascending.
Tie-break by campaign_id ascending.
Take first 10.
```

### Step 7 — Implement CSV output writer

Write:

```text
results/top10_ctr.csv
results/top10_cpa.csv
```

Header:

```csv
campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA
```

Formatting:

```text
total_spend: %.2f
CTR: %.4f
CPA: %.2f
```

If CPA is nil, write an empty value.

### Step 8 — Add tests

Create tests for:

1. Aggregation by campaign.
2. CTR calculation.
3. CPA calculation.
4. Zero impressions.
5. Zero conversions.
6. Malformed rows.
7. Top 10 CTR sorting.
8. Top 10 CPA sorting.
9. CSV output format.
10. CLI integration using `testdata/sample.csv`.

Sample test data:

```csv
campaign_id,date,impressions,clicks,spend,conversions
CMP001,2025-01-01,100,10,20.00,2
CMP001,2025-01-02,300,30,60.00,3
CMP002,2025-01-01,200,20,100.00,0
CMP003,2025-01-01,1000,50,25.00,5
```

Expected:

```text
CMP001:
total_impressions = 400
total_clicks = 40
total_spend = 80.00
total_conversions = 5
CTR = 0.1000
CPA = 16.00

CMP002:
total_impressions = 200
total_clicks = 20
total_spend = 100.00
total_conversions = 0
CTR = 0.1000
CPA = nil

CMP003:
total_impressions = 1000
total_clicks = 50
total_spend = 25.00
total_conversions = 5
CTR = 0.0500
CPA = 5.00
```

### Step 9 — Add benchmark instructions

The README must include how to benchmark:

```bash
/usr/bin/time -v ./aggregator --input ad_data.csv --output results/
```

Record:

```text
Elapsed wall clock time
Maximum resident set size
Rows processed
Rows skipped
Unique campaigns
```

Create:

```text
benchmark/benchmark.log
```

Add benchmark result after running the real file. If the real file is not available, create a placeholder log and clearly state that benchmark should be updated after running with the full dataset.

### Step 10 — Add Dockerfile

Create a Dockerfile that:

* Uses a Go image for build stage.
* Builds the binary.
* Uses a minimal runtime image.
* Runs the aggregator binary.

Example usage:

```bash
docker build -t ad-aggregator .
docker run --rm -v "$PWD:/data" ad-aggregator --input /data/ad_data.csv --output /data/results
```

## README Requirements

Create a professional `README.md` with these sections:

```text
# Ad Performance Aggregator

## Overview
Explain the challenge.

## Features
- Streaming CSV processing
- Memory-efficient aggregation
- Top 10 CTR output
- Top 10 CPA output
- Error handling
- Tests
- Optional Docker support

## Requirements
- Go version
- OS tested

## Setup
How to clone and build.

## How to Run
CLI examples.

## Input Format
CSV schema.

## Output Format
Explanation of top10_ctr.csv and top10_cpa.csv.

## Implementation Details
Explain streaming approach and memory optimization.

## Error Handling
Explain malformed rows, zero conversions, zero impressions.

## Tests
Command:
go test ./...

## Benchmark
Include measured processing time and memory usage, or a placeholder if not yet measured.

## Docker
Docker build and run commands.

## Libraries Used
Mention Go standard library packages.

## AI Usage
Mention PROMPTS.md if AI was used.
```

## PROMPTS.md Requirements

Create a `PROMPTS.md` file documenting AI usage.

It should say:

```text
# PROMPTS.md

This file documents prompts used during development.

## Prompt 1
<original prompt or summary>

## Notes
AI was used for planning, code structure, testing ideas, and documentation assistance.
All generated code was reviewed and adjusted manually.
```

## Quality Requirements

The final code must:

* Be clean and readable.
* Use meaningful names.
* Avoid dead code.
* Avoid unnecessary comments.
* Handle errors properly.
* Be deterministic.
* Pass all tests.
* Be easy to run.
* Be memory-efficient.
* Include clear documentation.
* Be ready for GitHub submission.

## Final Validation

Before finishing, run or provide instructions to run:

```bash
go test ./...
go build -o aggregator ./cmd/aggregator
./aggregator --input testdata/sample.csv --output results/
```

If the full `ad_data.csv` exists locally, also run:

```bash
/usr/bin/time -v ./aggregator --input ad_data.csv --output results/
```

Check that these files exist:

```text
results/top10_ctr.csv
results/top10_cpa.csv
README.md
PLAN.md
PROMPTS.md
Dockerfile
benchmark/benchmark.log
```

Check output file headers:

```csv
campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA
```

Make sure not to commit:

```text
ad_data.csv
ad_data.csv.zip
```

## Final Deliverable

Produce the complete repository files and code.
Do not only explain what to do. Actually create the implementation, tests, documentation, Dockerfile, sample data, and output files from the sample data.

The repository must be ready to submit as a GitHub link to the interviewer.
