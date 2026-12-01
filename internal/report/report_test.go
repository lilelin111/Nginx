package report

import (
	"Nginx/internal/analyzer"
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestBuildSortAndLimitsTopN(t *testing.T) {
	location := time.UTC
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, location)
	snapshot := analyzer.Snapshot{
		IPCounts: map[string]uint64{
			"203.0.113.8":  2,
			"198.51.100.7": 1,
		},
		StatusCounts: map[int]uint64{
			200: 2,
			404: 1,
		},
		PathCounts: map[string]uint64{
			"/api/users": 2,
			"/missing":   1,
		},
		BucketCounts: map[int64]uint64{
			now.Add(-time.Hour).Unix(): 2,
			now.Unix():                 1,
		},
		TotalLines:    4,
		ParsedLines:   3,
		IncludedLines: 3,
		InvalidLines:  1,
		FirstEvent:    now.Add(-55 * time.Minute),
		LastEvent:     now.Add(-55 * time.Minute),
		Bucket:        time.Hour,
		Location:      location,
		TimeZone:      "UTC",
		SourceFormat:  "nginx-combined",
		GenerateAt:    now,
	}
	result := Build(snapshot, 1)
	if len(result.TopIPs) != 1 {
		t.Fatalf("Top IP 排序错误: %#v", result.TopIPs)
	}
	if result.Summary.BusiestIP == nil {
		t.Fatal("BusiestIP 不应为空")
	}
	if result.Summary.BusiestStatus == nil || result.Summary.BusiestStatus.StatusCode != 200 {
		t.Fatalf("状态码排序错误: %#v", result.StatusCodes)
	}
	if result.Summary.BusiestPeriod == nil {
		t.Fatal("访问高峰时间段不应为空")
	}
	var buffer bytes.Buffer
	if err := WriteJSON(&buffer, result); err != nil {
		t.Fatal("WriteJSON()返回错误：%v", err)
	}
	if !json.Valid(buffer.Bytes()) {
		t.Fatal("输出不是有效JSON")
	}
}
