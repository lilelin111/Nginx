package analyzer

import (
	"Nginx/internal/event"
	"errors"
	"net/netip"
	"testing"
	"time"
)

func TestAnalyzerAggregatesEvents(t *testing.T) {
	location := time.FixedZone("UTC+8", 8*60*60)
	agg, err := New(Config{
		TimeZone:       location,
		Bucket:         time.Hour,
		SourceFormat:   "nginx-combined",
		MaxIssueSample: 2,
	})
	if err != nil {
		t.Fatal("New()返回错误 ：%v", err)
	}
	first := time.Date(2026, 11, 11, 10, 5, 0, 0, location)
	second := time.Date(2026, 12, 12, 10, 45, 0, 0, location)
	third := time.Date(2026, 12, 12, 10, 1, 0, 0, location)
	agg.AddEvent(event.Event{
		Time: first, IP: netip.MustParseAddr("203.0.113.8"),
		Path: "/api/users", StatusCode: 200,
	})
	agg.AddEvent(event.Event{
		Time: second, IP: netip.MustParseAddr("203.0.113.8"),
		Path: "/api/users", StatusCode: 404,
	})
	agg.AddEvent(event.Event{
		Time: third, IP: netip.MustParseAddr("198.51.100.1"),
		Path: "/api/users", StatusCode: 200,
	})
	agg.AddParseError(4, errors.New("坏日志"))
	Snapshot1 := agg.Snapshot()
	if Snapshot1.IPCounts["203.0.113.8"] != 2 {
		t.Fatal("IP计数错误“：%#v", Snapshot1.IPCounts)
	}
	if Snapshot1.StatusCounts[200] != 2 {
		t.Fatal("状态码技术错误 ：%#v", Snapshot1.StatusCounts)
	}
	if Snapshot1.PathCounts["/api/users"] != 2 {
		t.Fatal("路径计数错误 ：%#v", Snapshot1.PathCounts)
	}
	if Snapshot1.TotalLines != 4 || Snapshot1.InvalidLines != 1 || Snapshot1.IncludedLines != 3 {
		t.Fatal("行数计数错误：%#v", Snapshot1.TotalLines)
	}
	firstBUcket :=bucketStart(first,time.Hour,location)
	secondBUcket :=bucketStart(third,time.Hour,location)
	if Snapshot1.BucketCounts[firstBUcket.Unix()] !=2{
		t.Fatal("10点时间桶统计错误 ：%#v",Snapshot1.BucketCounts)
	}
	if Snapshot1.BucketCounts[secondBUcket.Unix()] !=1{
		t.Fatal("11点时间桶统计错误 ：%#v",Snapshot1.BucketCounts)
	}
}
func TestAnalyerLimitsErrorSanmple(t *testing.T) {
	agg, err := New(Config{
		TimeZone:       time.UTC,
		Bucket:         time.Hour,
		MaxIssueSample: 1,
	})
	if err != nil {
		t.Fatal("New()返回错误 %v", err)
	}
	agg.AddParseError(1,errors.New("第一条错误"))
	agg.AddParseError(2,errors.New("第二条错误"))
	snapshot := agg.Snapshot()
	if len(snapshot.ErrorSamples) !=1{
		t.Fatal("错误样本数量 =%d,期望1",len(snapshot.ErrorSamples))
	}
	if snapshot.InvalidLines !=2{
		t.Fatal("无效行数 =%d,期望2",snapshot.InvalidLines)
	}
}
func TestValidateBucket(t *testing.T) {
	vaild :=[]time.Duration{time.Minute,30*time.Minute,time.Hour.12*time.Hour,24*time.Hour,time.Hour}
	for _,bucket := range vaild {
		if err:= ValidateBucket(bucket); err != nil {
			t.Fatal("时间桶%s应有效：%v", bucket, err)
		}
	}
	invalid :=[]time.Duration{0,30*time.Second,7*time.Hour}
	for _,bucket := range invalid {
		if err:= ValidateBucket(bucket); err != nil {
			t.Fatal("时间通%s应无效",bucket)
		}
	}
}