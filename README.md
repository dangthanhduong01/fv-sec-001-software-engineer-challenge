# Ad Performance Aggregator

CLI application for streaming advertising performance data from CSV and writing top campaign reports.

The implementation follows the requirements in [PLAN.md](PLAN.md): it reads CSV data in streaming mode, aggregates by campaign, skips malformed rows by default, and supports strict mode.

## Requirements

- Go 1.24 or newer
- A CSV input file with this header:

```csv
campaign_id,date,impressions,clicks,spend,conversions
```

The large production input file is intentionally not committed. Use `data/sample.csv` for a small local check.

## Setup instructions

```bash
go mod download
```

Build the CLI:

```bash
go build -o aggregator ./cmd/aggregator
```

## How to run

Run with Go:

```bash
go run ./cmd/aggregator --input data/ad_data.csv --output results/
```

Run the built binary:

```bash
./aggregator --input data/ad_data.csv --output results/
```

Optional flags:

```text
--strict  Stop on the first malformed row
--limit   Process only the first N data rows
```

Examples:

```bash
./aggregator --input data/sample.csv --output results/
./aggregator --input data/ad_data.csv --output results/ --limit 1000
./aggregator --input data/sample.csv --output results/ --strict
```

## Outputs

- `results/top10_ctr.csv`
- `results/top10_cpa.csv`

Both output files use this header:

```csv
campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA
```

`top10_ctr.csv` contains the highest CTR campaigns, sorted by CTR descending and then `campaign_id` ascending.

`top10_cpa.csv` contains the lowest CPA campaigns, sorted by CPA ascending and then `campaign_id` ascending. Campaigns with zero conversions are excluded from this file.

## Tests

```bash
go test ./...
```

The tests cover aggregation, CTR/CPA calculation, zero conversions, malformed rows, strict mode, sorting, output formatting, and an integration run using `data/ad_data.csv` with a limit.

## Benchmark

Build first:

```bash
go build -o aggregator ./cmd/aggregator
```

Run the benchmark command:

```bash
/usr/bin/time -v ./aggregator --input ad_data.csv --output results/
```

Record these values in `benchmark/benchmark.log` after running against the full dataset:

- Elapsed wall clock time
- Maximum resident set size
- Rows processed
- Rows skipped
- Unique campaigns

## Docker

Build the image:

```bash
docker build -t ad-performance-aggregator .
```

Run against files in the current working directory:

```bash
docker run --rm \
  -v "$PWD:/data" \
  ad-performance-aggregator \
  --input /data/data/sample.csv \
  --output /data/results
```

Run against the large local input file:

```bash
docker run --rm \
  -v "$PWD:/data" \
  ad-performance-aggregator \
  --input /data/ad_data.csv \
  --output /data/results
```

## Implementation Details

- Uses Go standard library only.
- Uses `encoding/csv.Reader.Read()` to stream records one at a time.
- Does not use `csv.ReadAll()`.
- Does not store raw rows in memory.
- Aggregates into `map[string]*CampaignAgg`, keyed by `campaign_id`.
- Sorts only aggregated campaign results.
- Memory usage is proportional to the number of unique campaigns, not the number of input rows.
- Default malformed-row behavior is skip and count.
- `--strict` stops on the first malformed row and exits non-zero.
- `--limit` processes only the first N data rows, which is useful for quick checks.

Expected complexity:

```text
Time: O(N + C log C)
Memory: O(C)
```

Where `N` is the number of CSV rows and `C` is the number of unique campaigns.

## Libraries used
```
  "encoding/csv"
    "errors"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "runtime"
    "sort"
    "strconv"
    "strings"
    "time"
```
## Processing time for the 1GB file
`9.271174882s`
## Memory usage: 
`2180376 bytes`
## Output directory: 
`results/`

## AI Usage

This repository was developed with AI assistance from Codex. AI was used to:

- Interpret the challenge requirements in `PLAN.md`.
- Scaffold the Go CLI project structure.
- Implement streaming aggregation, ranking, CSV output, and tests.
- Generate documentation and operational commands.

Human review remains important. Validate the outputs, run the tests, and update `benchmark/benchmark.log` with measurements from the real full-size dataset before submission.

## Notes

- The large source file `ad_data.csv` is intentionally ignored.
- The implementation must stream input data and avoid loading the full CSV into memory.
- The output directory must already exist.
