package domain

import "time"

// Observation describes the most recent committed source snapshot.
// ObservedCount counts distinct visible releases, including on a partial page.
// ReportedCount is the adapter's total and may exceed ObservedCount.
type Observation struct {
	Generation         int64     `json:"generation"`
	ObservedAt         time.Time `json:"observed_at"`
	ObservedCount      int64     `json:"observed_count"`
	ReportedCount      int64     `json:"reported_count"`
	Mode               WatchMode `json:"mode"`
	Complete           bool      `json:"complete"`
	Warnings           []string  `json:"warnings"`
	LastGoodGeneration *int64    `json:"last_good_generation"`
}
