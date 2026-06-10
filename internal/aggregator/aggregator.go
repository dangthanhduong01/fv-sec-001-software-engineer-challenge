package aggregator

import (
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

	"github.com/fv-sec/ad-performance-aggregator/internal/csvio"
)

const (
	TopCTRFile = "top10_ctr.csv"
	TopCPAFile = "top10_cpa.csv"
)

var expectedHeader = []string{
	"campaign_id",
	"date",
	"impressions",
	"clicks",
	"spend",
	"conversions",
}

type Options struct {
	InputPath string
	OutputDir string
	Strict    bool
	Limit     int64
}

type Summary struct {
	RowsProcessed   int64
	RowsSkipped     int64
	UniqueCampaigns int
	ProcessingTime  time.Duration
	MemoryUsage     uint64
	OutputDir       string
}

type CampaignAgg struct {
	CampaignID       string
	TotalImpressions int64
	TotalClicks      int64
	TotalSpend       float64
	TotalConversions int64
}

func Run(opts Options) (Summary, error) {
	start := time.Now()

	if strings.TrimSpace(opts.InputPath) == "" {
		return Summary{}, errors.New("input path is required")
	}
	if strings.TrimSpace(opts.OutputDir) == "" {
		return Summary{}, errors.New("output directory is required")
	}
	if opts.Limit < 0 {
		return Summary{}, errors.New("limit must be greater than or equal to 0")
	}

	info, err := os.Stat(opts.OutputDir)
	if err != nil {
		return Summary{}, fmt.Errorf("output directory: %w", err)
	}
	if !info.IsDir() {
		return Summary{}, fmt.Errorf("output path is not a directory: %s", opts.OutputDir)
	}

	file, err := os.Open(opts.InputPath)
	if err != nil {
		return Summary{}, fmt.Errorf("input file: %w", err)
	}
	defer file.Close()

	aggs, processed, skipped, err := AggregateCSV(file, opts.Strict, opts.Limit)
	if err != nil {
		return Summary{}, err
	}

	if err := csvio.WriteCampaignRows(filepath.Join(opts.OutputDir, TopCTRFile), TopByCTR(aggs, 10)); err != nil {
		return Summary{}, fmt.Errorf("write %s: %w", TopCTRFile, err)
	}
	if err := csvio.WriteCampaignRows(filepath.Join(opts.OutputDir, TopCPAFile), TopByCPA(aggs, 10)); err != nil {
		return Summary{}, fmt.Errorf("write %s: %w", TopCPAFile, err)
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	return Summary{
		RowsProcessed:   processed,
		RowsSkipped:     skipped,
		UniqueCampaigns: len(aggs),
		ProcessingTime:  time.Since(start),
		MemoryUsage:     mem.Alloc,
		OutputDir:       opts.OutputDir,
	}, nil
}

func AggregateCSV(r io.Reader, strict bool, limit int64) (map[string]*CampaignAgg, int64, int64, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.ReuseRecord = true

	header, err := reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, 0, 0, errors.New("CSV header is missing")
		}
		return nil, 0, 0, fmt.Errorf("read CSV header: %w", err)
	}
	if !validHeader(header) {
		return nil, 0, 0, fmt.Errorf("invalid CSV header: got %v", header)
	}

	aggs := make(map[string]*CampaignAgg)
	var processed int64
	var skipped int64
	var seen int64

	for {
		if limit > 0 && seen >= limit {
			break
		}

		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		seen++
		if err != nil {
			skipped++
			if strict {
				return nil, processed, skipped, fmt.Errorf("malformed row %d: %w", seen+1, err)
			}
			continue
		}

		row, err := parseRecord(record)
		if err != nil {
			skipped++
			if strict {
				return nil, processed, skipped, fmt.Errorf("malformed row %d: %w", seen+1, err)
			}
			continue
		}

		agg := aggs[row.CampaignID]
		if agg == nil {
			agg = &CampaignAgg{CampaignID: row.CampaignID}
			aggs[row.CampaignID] = agg
		}

		agg.TotalImpressions += row.Impressions
		agg.TotalClicks += row.Clicks
		agg.TotalSpend += row.Spend
		agg.TotalConversions += row.Conversions
		processed++
	}

	return aggs, processed, skipped, nil
}

func CTR(clicks int64, impressions int64) float64 {
	if impressions == 0 {
		return 0
	}
	return float64(clicks) / float64(impressions)
}

func CPA(spend float64, conversions int64) *float64 {
	if conversions == 0 {
		return nil
	}
	cpa := spend / float64(conversions)
	return &cpa
}

func TopByCTR(aggs map[string]*CampaignAgg, limit int) []csvio.CampaignRow {
	rows := campaignRows(aggs, true)
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].CTR == rows[j].CTR {
			return rows[i].CampaignID < rows[j].CampaignID
		}
		return rows[i].CTR > rows[j].CTR
	})
	return take(rows, limit)
}

func TopByCPA(aggs map[string]*CampaignAgg, limit int) []csvio.CampaignRow {
	rows := campaignRows(aggs, false)
	sort.Slice(rows, func(i, j int) bool {
		left := *rows[i].CPA
		right := *rows[j].CPA
		if left == right {
			return rows[i].CampaignID < rows[j].CampaignID
		}
		return left < right
	})
	return take(rows, limit)
}

type parsedRow struct {
	CampaignID  string
	Impressions int64
	Clicks      int64
	Spend       float64
	Conversions int64
}

func parseRecord(record []string) (parsedRow, error) {
	if len(record) != len(expectedHeader) {
		return parsedRow{}, fmt.Errorf("expected %d columns, got %d", len(expectedHeader), len(record))
	}

	campaignID := strings.TrimSpace(record[0])
	if campaignID == "" {
		return parsedRow{}, errors.New("campaign_id is empty")
	}

	if _, err := time.Parse("2006-01-02", strings.TrimSpace(record[1])); err != nil {
		return parsedRow{}, fmt.Errorf("invalid date: %w", err)
	}

	impressions, err := parseIntField(record[2], "impressions")
	if err != nil {
		return parsedRow{}, err
	}
	clicks, err := parseIntField(record[3], "clicks")
	if err != nil {
		return parsedRow{}, err
	}
	spend, err := parseFloatField(record[4], "spend")
	if err != nil {
		return parsedRow{}, err
	}
	conversions, err := parseIntField(record[5], "conversions")
	if err != nil {
		return parsedRow{}, err
	}

	return parsedRow{
		CampaignID:  campaignID,
		Impressions: impressions,
		Clicks:      clicks,
		Spend:       spend,
		Conversions: conversions,
	}, nil
}

func parseIntField(value string, name string) (int64, error) {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", name, err)
	}
	return parsed, nil
}

func parseFloatField(value string, name string) (float64, error) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", name, err)
	}
	return parsed, nil
}

func validHeader(header []string) bool {
	if len(header) != len(expectedHeader) {
		return false
	}
	for i := range expectedHeader {
		if strings.TrimSpace(header[i]) != expectedHeader[i] {
			return false
		}
	}
	return true
}

func campaignRows(aggs map[string]*CampaignAgg, includeNilCPA bool) []csvio.CampaignRow {
	rows := make([]csvio.CampaignRow, 0, len(aggs))
	for _, agg := range aggs {
		cpa := CPA(agg.TotalSpend, agg.TotalConversions)
		if cpa == nil && !includeNilCPA {
			continue
		}
		rows = append(rows, csvio.CampaignRow{
			CampaignID:       agg.CampaignID,
			TotalImpressions: agg.TotalImpressions,
			TotalClicks:      agg.TotalClicks,
			TotalSpend:       agg.TotalSpend,
			TotalConversions: agg.TotalConversions,
			CTR:              CTR(agg.TotalClicks, agg.TotalImpressions),
			CPA:              cpa,
		})
	}
	return rows
}

func take(rows []csvio.CampaignRow, limit int) []csvio.CampaignRow {
	if limit <= 0 || len(rows) <= limit {
		return rows
	}
	return rows[:limit]
}
