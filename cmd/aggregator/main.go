package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/fv-sec/ad-performance-aggregator/internal/aggregator"
)

func main() {
	input := flag.String("input", "", "Path to input CSV file")
	output := flag.String("output", "", "Path to output directory")
	strict := flag.Bool("strict", false, "Stop on malformed row instead of skipping it")
	limit := flag.Int64("limit", 0, "Process only first N data rows")
	flag.Parse()

	if *input == "" || *output == "" {
		flag.Usage()
		os.Exit(2)
	}

	summary, err := aggregator.Run(aggregator.Options{
		InputPath: *input,
		OutputDir: *output,
		Strict:    *strict,
		Limit:     *limit,
	})
	if err != nil {
		log.Printf("error: %v", err)
		os.Exit(1)
	}

	fmt.Printf("Rows processed: %d\n", summary.RowsProcessed)
	fmt.Printf("Rows skipped: %d\n", summary.RowsSkipped)
	fmt.Printf("Unique campaigns: %d\n", summary.UniqueCampaigns)
	fmt.Printf("Processing time: %s\n", summary.ProcessingTime)
	fmt.Printf("Memory usage: %d bytes\n", summary.MemoryUsage)
	fmt.Printf("Output directory: %s\n", summary.OutputDir)
}
