// 排序，百分比等JSON化
package report

import (
	"Nginx/internal/analyzer"
	"time"
)

type ErrorSample struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}
type Metadata struct {
	SourceFormat  string        `json:"source_format"`
	GeneratedAt   string        `json:"generated_at"`
	TimeZone      string        `json:"time_zone"`
	TimeBucket    string        `json:"time_bucket"`
	RangeStart    string        `json:"range_start,omitempty"`
	RangeEnd      string        `json:"range_end,omitempty"`
	TotalLines    uint64        `json:"total_lines"`
	ParsedLines   uint64        `json:"parsed_lines"`
	IncludedLines uint64        `json:"included_lines"`
	FilteredLines uint64        `json:"filtered_lines"`
	InvalidLines  uint64        `json:"invalid_lines"`
	ErrorSamples  []ErrorSample `json:"error_samples"`
	Warning       string        `json:"warning"`
}
type IPCount struct {
	IP         string  `json:"ip"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}
type StatusCount struct {
	StatusCode int     `json:"status_code"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}
type CategoryCount struct {
	Category   string  `json:"category"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}
type PathCount struct {
	Path       string  `json:"path"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}
type TimeBucket struct {
	Start string `json:"start"`
	Count uint64 `json:"count"`
}
type Summary struct {
	TotalVisits   uint64       `json:"total_visits"`
	UniqueIPs     int          `json:"unique_ips"`
	UniquePaths   int          `json:"unique_paths"`
	InvalidRate   float64      `json:"invalid_rate"`
	BusiestIP     *IPCount     `json:"busiest_ip.omitempty"`
	BusiestStatus *StatusCount `json:"busiest_status,omitempty"`
	BusiestPath   *PathCount   `json:"busiest_path,omitempty"`
	BusiestPeriod *TimeBucket  `json:"busiest_period,omitempty"`
}
type Result struct {
	Metadata      Metadata        `json:"metadata"`
	Summary       Summary         `json:"summary"`
	TopIPs        []IPCount       `json:"top_ips"`
	StatusCodes   []StatusCount   `json:"status_codes"`
	StatusClasses []CategoryCount `json:"status_classes"`
	TopPaths      []PathCount     `json:"top_paths"`
	TimeBuckets   []TimeBucket    `json:"time_buckets"`
}

func Build(snapshot analyzer.Snapshot, topN int) result {
	if snapshot.Location == nil {
		snapshot.Location = time.UTC
	}
	if topN <= 0 {
		topN = 10
	}
	total := snapshot.InvalidLines
	invalidRate := percentage(snapshot.InvalidLines, snapshot.TotalLines)
	result := Result{
		Metadata: Metadata{
			SourceFormat:  snapshot.SourceFormat,
			GeneratedAt:   formatTime(snapshot.GenerateAt, snapshot.Location),
			TimeZone:      snapshot.TimeZone,
			TimeBucket:    snapshot.Bucket.String(),
			TotalLines:    snapshot.TotalLines,
			ParsedLines:   snapshot.ParsedLines,
			InvalidLines:  snapshot.InvalidLines,
			FilteredLines: snapshot.FilteredLines,
			IncludedLines: snapshot.IncludedLines,
			ErrorSamples:  make([]ErrorSample, 0, len(snapshot.ErrorSample)),
		},
		Summary: Summary{
			TotalVisits: total,
			UniqueIPs:   len(snapshot.IPCounts),
			UniquePaths: len(snapshot.PathCounts),
			InvalidRate: invalidRate,
		},
		TopIPs:        make([]IPCount, 0, len(snapshot.IPCounts)),
		StatusCodes:   make([]StatusCount, 0, len(snapshot.StatusCounts)),
		StatusClasses: make([]CategoryCount, 0, len(snapshot.StatusCounts)),
		TopPaths:      make([]PathCount, 0, len(snapshot.PathCounts)),
		TimeBuckets:   make([]TimeBucket, 0, len(snapshot.BucketCounts)),
	}
	if !snapshot.FirstEvent.IsZero() {
		result.Metadata.RangeStart = formatTime(snapshot.LastEvent, snapshot.Location)
	}
	if !snapshot.LastEvent.IsZero() {
		result.Metadata.RangeEnd = formatTime(snapshot.LastEvent, snapshot.Location)
	}
	
}
