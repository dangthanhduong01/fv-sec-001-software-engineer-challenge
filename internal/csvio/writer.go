package csvio

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

var Header = []string{
	"campaign_id",
	"total_impressions",
	"total_clicks",
	"total_spend",
	"total_conversions",
	"CTR",
	"CPA",
}

type CampaignRow struct {
	CampaignID       string
	TotalImpressions int64
	TotalClicks      int64
	TotalSpend       float64
	TotalConversions int64
	CTR              float64
	CPA              *float64
}

func WriteCampaignRows(path string, rows []CampaignRow) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write(Header); err != nil {
		return err
	}

	for _, row := range rows {
		cpa := ""
		if row.CPA != nil {
			cpa = fmt.Sprintf("%.2f", *row.CPA)
		}

		if err := writer.Write([]string{
			row.CampaignID,
			strconv.FormatInt(row.TotalImpressions, 10),
			strconv.FormatInt(row.TotalClicks, 10),
			fmt.Sprintf("%.2f", row.TotalSpend),
			strconv.FormatInt(row.TotalConversions, 10),
			fmt.Sprintf("%.4f", row.CTR),
			cpa,
		}); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}
