package csvio

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteCampaignRowsUsesExactFormatting(t *testing.T) {
	cpa := 20.0
	path := filepath.Join(t.TempDir(), "top10_ctr.csv")

	err := WriteCampaignRows(path, []CampaignRow{
		{
			CampaignID:       "CMP042",
			TotalImpressions: 125000,
			TotalClicks:      6250,
			TotalSpend:       12500.5,
			TotalConversions: 625,
			CTR:              0.05,
			CPA:              &cpa,
		},
		{
			CampaignID:       "CMP000",
			TotalImpressions: 0,
			TotalClicks:      0,
			TotalSpend:       7,
			TotalConversions: 0,
			CTR:              0,
			CPA:              nil,
		},
	})
	if err != nil {
		t.Fatalf("WriteCampaignRows returned error: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}

	want := "campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA\n" +
		"CMP042,125000,6250,12500.50,625,0.0500,20.00\n" +
		"CMP000,0,0,7.00,0,0.0000,\n"
	if string(got) != want {
		t.Fatalf("CSV output mismatch\ngot:\n%s\nwant:\n%s", string(got), want)
	}
}
