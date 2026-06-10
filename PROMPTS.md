# PROMPTS.md

## Prompt 1

Read PLAN.md carefully. Do not implement yet.
First, summarize what you understand about the requirements, the output files, the CLI interface, and the memory constraints.
Then propose the repository structure you will create.

## Prompt 2

Now create the project structure, Go module, .gitignore, sample CSV file, and initial README/PLAN/PROMPTS placeholders. Do not implement the full logic yet.

## Prompt 3

Implement the streaming CSV aggregation logic in Go. It must not use csv.ReadAll(). It must support skipping malformed rows by default and strict mode via --strict.

## Prompt 4

Implement CTR/CPA calculation, top 10 CTR sorting, top 10 CPA sorting, and CSV output writer with exact formatting.

## Prompt 5

Implement the CLI flags --input, --output, --strict, and --limit. Print a final summary including rows processed, rows skipped, unique campaigns, processing time, memory usage, and output directory.

## Prompt 6

Add unit tests and integration tests using data/ad_data.csv. Test aggregation, CTR, CPA, zero conversions, malformed rows, sorting, and output CSV formatting.

## Prompt 7

Run go test ./... and fix all failures. Then run the CLI with data/ad_data.csv and show the generated output files.

## Prompt 8

Create a Dockerfile and update README.md with setup, run instructions, tests, benchmark command, Docker usage, implementation details, and AI usage.

## Prompt 9

Perform final validation. Check that the code is clean, no dead code exists, all files required for submission exist, and ad_data.csv/ad_data.csv.zip are ignored.