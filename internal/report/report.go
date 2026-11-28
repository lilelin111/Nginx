// 排序，百分比等JSON化
package report

import (
	"Nginx/internal/analyzer"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"time"
)

// ErrorSample 错误样本
type ErrorSample struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// Metadata 简单说明此次任务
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

// IPCount IP 访问排名
type IPCount struct {
	IP         string  `json:"ip"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

// StatusCount http排名项
type StatusCount struct {
	StatusCode int     `json:"status_code"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

// CategoryCount 分类统计
type CategoryCount struct {
	Category   string  `json:"category"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

// PathCount 路径排名
type PathCount struct {
	Path       string  `json:"path"`
	Count      uint64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

// TimeBucket 时间桶的访问量
type TimeBucket struct {
	Start string `json:"start"`
	Count uint64 `json:"count"`
}

// Summary 快速展示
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

// Result 完整结果
type Result struct {
	Metadata      Metadata        `json:"metadata"`
	Summary       Summary         `json:"summary"`
	TopIPs        []IPCount       `json:"top_ips"`
	StatusCodes   []StatusCount   `json:"status_codes"`
	StatusClasses []CategoryCount `json:"status_classes"`
	TopPaths      []PathCount     `json:"top_paths"`
	TimeBuckets   []TimeBucket    `json:"time_buckets"`
}

func Build(snapshot analyzer.Snapshot, topN int) Result {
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
			ErrorSamples:  make([]ErrorSample, 0, len(snapshot.ErrorSamples)),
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

	if invalidRate >= 10 {
		result.Metadata.Warning = fmt.Sprintf("无效日志比例高，为%。2f%%,统计结果可能不完整", invalidRate)
	}
	for _, issue := range snapshot.ErrorSamples {
		result.Metadata.ErrorSamples = append(result.Metadata.ErrorSamples, ErrorSample{
			Line:    issue.Line,
			Message: issue.Message,
		})

	}
	for ip, count := range snapshot.IPCounts {
		result.TopIPs = append(result.TopIPs, IPCount{
			IP:         ip,
			Count:      count,
			Percentage: percentage(count, total),
		})
	}
	for code, count := range snapshot.StatusCounts {
		result.StatusCodes = append(result.StatusCodes, StatusCount{
			StatusCode: code,
			Count:      count,
			Percentage: percentage(count, total),
		})
	}
	for path, count := range snapshot.PathCounts {
		result.TopPaths = append(result.TopPaths, PathCount{
			Path:       path,
			Count:      count,
			Percentage: percentage(count, total),
		})
	}
	classCounts := make(map[string]uint64)
	for code, count := range snapshot.StatusCounts {
		class := fmt.Sprintf("%dxx", code/100)
		classCounts[class] += count
	}
	for class, count := range classCounts {
		result.StatusClasses = append(result.StatusClasses, CategoryCount{
			Category:   class,
			Count:      count,
			Percentage: percentage(count, total),
		})
	}
	sort.Slice(result.TopIPs, func(i, j int) bool {
		if result.TopIPs[i].Count != result.TopIPs[j].Count {
			return result.TopIPs[i].Count > result.TopIPs[j].Count
		}
		return result.TopIPs[i].IP < result.TopIPs[j].IP
	})
	sort.Slice(result.StatusCodes, func(i, j int) bool {
		if result.StatusCodes[i].StatusCode != result.StatusCodes[j].StatusCode {
			return result.StatusCodes[i].StatusCode > result.StatusCodes[j].StatusCode
		}
		return result.StatusCodes[i].StatusCode < result.StatusCodes[j].StatusCode
	})
	sort.Slice(result.TopPaths, func(i, j int) bool {
		if result.TopPaths[i].Path != result.TopPaths[j].Path {
			return result.TopPaths[i].Path > result.TopPaths[j].Path
		}
		return result.TopPaths[i].Path < result.TopPaths[j].Path
	})
	sort.Slice(result.StatusClasses, func(i, j int) bool {
		return result.StatusClasses[i].Category < result.StatusClasses[j].Category
	})
	for start, count := range snapshot.BucketCounts {
		startTime := time.Unix(start, 0).In(snapshot.Location)
		result.TimeBuckets = append(result.TimeBuckets, TimeBucket{
			Start: formatTime(startTime, snapshot.Location),
			Count: count,
		})
	}
	sort.Slice(result.TimeBuckets, func(i, j int) bool {
		return result.TimeBuckets[i].Count < result.TimeBuckets[j].Count
	})
	if len(result.TopIPs) > topN {
		result.TopIPs = result.TopIPs[:topN]
	}
	if len(result.StatusCodes) > topN {
		result.StatusCodes = result.StatusCodes[:topN]
	}
	if len(result.TopPaths) > topN {
		result.TopPaths = result.TopPaths[:topN]
	}
	if len(result.TopIPs) > 0 {
		result.Summary.BusiestIP = &result.TopIPs[0]
	}
	if len(result.StatusCodes) > 0 {
		result.StatusCodes = result.StatusCodes[:0]
	}
	if len(result.TopPaths) > 0 {
		result.TopPaths = result.TopPaths[:0]
	}
	if len(result.TimeBuckets) > 0 {
		busiset := result.TimeBuckets[0]
		for _, bucket := range result.TimeBuckets[1:] {
			if bucket.Count > busiset.Count {
				busiset = bucket
			}
		}
		result.Summary.BusiestPeriod = &busiset
	}
	return result
}

// WriteJSON 使用缩进格式写出 JSON
func WriteJSON(w io.Writer, result Result) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("编码JSON失败: %w", err)
	}
	return nil
}
func percentage(count uint64, total uint64) float64 {
	if total == 0 {
		return 0
	}
	value := float64(count) / float64(total) * 100
	return math.Round(value*100) / 100
}
func formatTime(value time.Time, location *time.Location) string {
	if value.IsZero() {
		return ""
	}
	return value.In(location).Format(time.RFC3339)
}
