package aggregator

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAggregateCSVAggregatesCampaigns(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"campaign_id,date,impressions,clicks,spend,conversions",
		"CMP001,2025-01-01,100,10,20.00,2",
		"CMP001,2025-01-02,300,30,60.00,3",
		"CMP002,2025-01-01,200,20,100.00,0",
		"CMP003,2025-01-01,1000,50,25.00,5",
	}, "\n"))

	aggs, processed, skipped, err := AggregateCSV(input, false, 0)
	if err != nil {
		t.Fatalf("AggregateCSV returned error: %v", err)
	}

	if processed != 4 {
		t.Fatalf("processed = %d, want 4", processed)
	}
	if skipped != 0 {
		t.Fatalf("skipped = %d, want 0", skipped)
	}
	if len(aggs) != 3 {
		t.Fatalf("unique campaigns = %d, want 3", len(aggs))
	}

	assertAgg(t, aggs["CMP001"], "CMP001", 400, 40, 80.00, 5)
	assertAgg(t, aggs["CMP002"], "CMP002", 200, 20, 100.00, 0)
	assertAgg(t, aggs["CMP003"], "CMP003", 1000, 50, 25.00, 5)
}

func TestAggregateCSVSkipsMalformedRowsByDefault(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"campaign_id,date,impressions,clicks,spend,conversions",
		"CMP001,2025-01-01,100,10,20.00,2",
		"CMP_BAD,2025-01-01,not-an-int,10,20.00,2",
		",2025-01-01,100,10,20.00,2",
		"CMP001,2025-01-02,300,30,60.00,3",
	}, "\n"))

	aggs, processed, skipped, err := AggregateCSV(input, false, 0)
	if err != nil {
		t.Fatalf("AggregateCSV returned error: %v", err)
	}

	if processed != 2 {
		t.Fatalf("processed = %d, want 2", processed)
	}
	if skipped != 2 {
		t.Fatalf("skipped = %d, want 2", skipped)
	}
	if len(aggs) != 1 {
		t.Fatalf("unique campaigns = %d, want 1", len(aggs))
	}

	got := aggs["CMP001"]
	if got == nil {
		t.Fatal("CMP001 aggregate missing")
	}
	if got.TotalImpressions != 400 || got.TotalClicks != 40 || got.TotalSpend != 80 || got.TotalConversions != 5 {
		t.Fatalf("unexpected aggregate: %+v", got)
	}
}

func TestAggregateCSVStrictModeStopsOnMalformedRow(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"campaign_id,date,impressions,clicks,spend,conversions",
		"CMP001,2025-01-01,100,10,20.00,2",
		"CMP_BAD,2025-01-01,not-an-int,10,20.00,2",
		"CMP002,2025-01-01,200,20,40.00,4",
	}, "\n"))

	_, processed, skipped, err := AggregateCSV(input, true, 0)
	if err == nil {
		t.Fatal("AggregateCSV returned nil error in strict mode")
	}
	if processed != 1 {
		t.Fatalf("processed = %d, want 1", processed)
	}
	if skipped != 1 {
		t.Fatalf("skipped = %d, want 1", skipped)
	}
}

func TestCTRAndCPA(t *testing.T) {
	if got := CTR(40, 400); got != 0.1 {
		t.Fatalf("CTR = %f, want 0.1", got)
	}

	cpa := CPA(80, 5)
	if cpa == nil {
		t.Fatal("CPA returned nil, want value")
	}
	if *cpa != 16 {
		t.Fatalf("CPA = %f, want 16", *cpa)
	}
}

func TestMetricsHandleZeroDenominators(t *testing.T) {
	if got := CTR(10, 0); got != 0 {
		t.Fatalf("CTR with zero impressions = %f, want 0", got)
	}
	if got := CPA(100, 0); got != nil {
		t.Fatalf("CPA with zero conversions = %v, want nil", *got)
	}
}

func TestTopByCPAExcludesZeroConversions(t *testing.T) {
	aggs := map[string]*CampaignAgg{
		"CMP_ZERO": {
			CampaignID:       "CMP_ZERO",
			TotalImpressions: 100,
			TotalClicks:      10,
			TotalSpend:       100,
			TotalConversions: 0,
		},
		"CMP_OK": {
			CampaignID:       "CMP_OK",
			TotalImpressions: 100,
			TotalClicks:      10,
			TotalSpend:       50,
			TotalConversions: 5,
		},
	}

	rows := TopByCPA(aggs, 10)
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}
	if rows[0].CampaignID != "CMP_OK" {
		t.Fatalf("CampaignID = %s, want CMP_OK", rows[0].CampaignID)
	}
}

func TestTopByCTRSortsDescendingWithCampaignIDTieBreakAndLimit(t *testing.T) {
	aggs := make(map[string]*CampaignAgg)
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("CMP%03d", i)
		aggs[id] = &CampaignAgg{
			CampaignID:       id,
			TotalImpressions: 100,
			TotalClicks:      int64(i),
			TotalSpend:       10,
			TotalConversions: 1,
		}
	}
	aggs["CMP_A_TIE"] = &CampaignAgg{
		CampaignID:       "CMP_A_TIE",
		TotalImpressions: 100,
		TotalClicks:      11,
		TotalSpend:       10,
		TotalConversions: 1,
	}

	rows := TopByCTR(aggs, 10)
	if len(rows) != 10 {
		t.Fatalf("len(rows) = %d, want 10", len(rows))
	}

	wantIDs := []string{"CMP011", "CMP_A_TIE", "CMP010", "CMP009", "CMP008", "CMP007", "CMP006", "CMP005", "CMP004", "CMP003"}
	for i, want := range wantIDs {
		if rows[i].CampaignID != want {
			t.Fatalf("rows[%d].CampaignID = %s, want %s", i, rows[i].CampaignID, want)
		}
	}
}

func TestRunIntegrationWithAdDataCSV(t *testing.T) {
	inputPath := filepath.Join("..", "..", "testdata", "ad_data.csv")
	if _, err := os.Stat(inputPath); err != nil {
		t.Skipf("integration fixture unavailable: %v", err)
	}

	outputDir := t.TempDir()
	summary, err := Run(Options{
		InputPath: inputPath,
		OutputDir: outputDir,
		Limit:     1000,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if summary.RowsProcessed != 1000 {
		t.Fatalf("RowsProcessed = %d, want 1000", summary.RowsProcessed)
	}
	if summary.RowsSkipped != 0 {
		t.Fatalf("RowsSkipped = %d, want 0", summary.RowsSkipped)
	}
	if summary.UniqueCampaigns == 0 {
		t.Fatal("UniqueCampaigns = 0, want at least 1")
	}

	assertOutputCSV(t, filepath.Join(outputDir, TopCTRFile), true)
	assertOutputCSV(t, filepath.Join(outputDir, TopCPAFile), false)
}

func assertAgg(t *testing.T, got *CampaignAgg, campaignID string, impressions int64, clicks int64, spend float64, conversions int64) {
	t.Helper()

	if got == nil {
		t.Fatalf("%s aggregate missing", campaignID)
	}
	if got.CampaignID != campaignID {
		t.Fatalf("CampaignID = %s, want %s", got.CampaignID, campaignID)
	}
	if got.TotalImpressions != impressions {
		t.Fatalf("%s TotalImpressions = %d, want %d", campaignID, got.TotalImpressions, impressions)
	}
	if got.TotalClicks != clicks {
		t.Fatalf("%s TotalClicks = %d, want %d", campaignID, got.TotalClicks, clicks)
	}
	if math.Abs(got.TotalSpend-spend) > 0.000001 {
		t.Fatalf("%s TotalSpend = %f, want %f", campaignID, got.TotalSpend, spend)
	}
	if got.TotalConversions != conversions {
		t.Fatalf("%s TotalConversions = %d, want %d", campaignID, got.TotalConversions, conversions)
	}
}

func assertOutputCSV(t *testing.T, path string, allowEmptyCPA bool) {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open output CSV: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		t.Fatalf("read output CSV header: %v", err)
	}

	wantHeader := []string{"campaign_id", "total_impressions", "total_clicks", "total_spend", "total_conversions", "CTR", "CPA"}
	for i, want := range wantHeader {
		if header[i] != want {
			t.Fatalf("header[%d] = %s, want %s", i, header[i], want)
		}
	}

	rowCount := 0
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("read output CSV record: %v", err)
		}
		rowCount++
		if rowCount > 10 {
			t.Fatalf("output CSV has more than 10 data rows")
		}
		if len(record) != len(wantHeader) {
			t.Fatalf("record %d has %d columns, want %d", rowCount+1, len(record), len(wantHeader))
		}
		if record[0] == "" {
			t.Fatalf("record %d has empty campaign_id", rowCount+1)
		}
		if !hasDecimalPlaces(record[3], 2) {
			t.Fatalf("record %d total_spend is not formatted with 2 decimals: %s", rowCount+1, record[3])
		}
		if !hasDecimalPlaces(record[5], 4) {
			t.Fatalf("record %d CTR is not formatted with 4 decimals: %s", rowCount+1, record[5])
		}
		if record[6] == "" {
			if !allowEmptyCPA {
				t.Fatalf("record %d has empty CPA in CPA output", rowCount+1)
			}
			continue
		}
		if !hasDecimalPlaces(record[6], 2) {
			t.Fatalf("record %d CPA is not formatted with 2 decimals: %s", rowCount+1, record[6])
		}
	}
	if rowCount == 0 {
		t.Fatal("output CSV has no data rows")
	}
}

func hasDecimalPlaces(value string, places int) bool {
	parts := strings.Split(value, ".")
	return len(parts) == 2 && len(parts[1]) == places
}
func TestTopByCPASortsAscendingExcludesZeroConversionsAndLimits(t *testing.T) {
	aggs := make(map[string]*CampaignAgg)
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("CMP%03d", i)
		aggs[id] = &CampaignAgg{
			CampaignID:       id,
			TotalImpressions: 100,
			TotalClicks:      10,
			TotalSpend:       float64(i + 1),
			TotalConversions: 1,
		}
	}
	aggs["CMP_ZERO"] = &CampaignAgg{
		CampaignID:       "CMP_ZERO",
		TotalImpressions: 100,
		TotalClicks:      10,
		TotalSpend:       0,
		TotalConversions: 0,
	}
	aggs["CMP_A_TIE"] = &CampaignAgg{
		CampaignID:       "CMP_A_TIE",
		TotalImpressions: 100,
		TotalClicks:      10,
		TotalSpend:       1,
		TotalConversions: 1,
	}

	rows := TopByCPA(aggs, 10)
	if len(rows) != 10 {
		t.Fatalf("len(rows) = %d, want 10", len(rows))
	}

	wantIDs := []string{"CMP000", "CMP_A_TIE", "CMP001", "CMP002", "CMP003", "CMP004", "CMP005", "CMP006", "CMP007", "CMP008"}
	for i, want := range wantIDs {
		if rows[i].CampaignID != want {
			t.Fatalf("rows[%d].CampaignID = %s, want %s", i, rows[i].CampaignID, want)
		}
	}
	for _, row := range rows {
		if row.CampaignID == "CMP_ZERO" {
			t.Fatal("zero-conversion campaign was included in top CPA rows")
		}
	}
}

func TestRunHonorsLimitAndReturnsSummary(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "ad_data.csv")
	input := strings.Join([]string{
		"campaign_id,date,impressions,clicks,spend,conversions",
		"CMP001,2025-01-01,100,10,20.00,2",
		"CMP002,2025-01-01,200,20,40.00,4",
		"CMP003,2025-01-01,300,30,60.00,6",
	}, "\n")
	if err := os.WriteFile(inputPath, []byte(input), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	outputDir := t.TempDir()
	summary, err := Run(Options{
		InputPath: inputPath,
		OutputDir: outputDir,
		Limit:     2,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if summary.RowsProcessed != 2 {
		t.Fatalf("RowsProcessed = %d, want 2", summary.RowsProcessed)
	}
	if summary.RowsSkipped != 0 {
		t.Fatalf("RowsSkipped = %d, want 0", summary.RowsSkipped)
	}
	if summary.UniqueCampaigns != 2 {
		t.Fatalf("UniqueCampaigns = %d, want 2", summary.UniqueCampaigns)
	}
	if summary.ProcessingTime <= 0 {
		t.Fatalf("ProcessingTime = %s, want positive duration", summary.ProcessingTime)
	}
	if summary.MemoryUsage == 0 {
		t.Fatal("MemoryUsage = 0, want non-zero")
	}
	if summary.OutputDir != outputDir {
		t.Fatalf("OutputDir = %s, want %s", summary.OutputDir, outputDir)
	}
	if _, err := os.Stat(filepath.Join(outputDir, TopCTRFile)); err != nil {
		t.Fatalf("top CTR output missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outputDir, TopCPAFile)); err != nil {
		t.Fatalf("top CPA output missing: %v", err)
	}
}
