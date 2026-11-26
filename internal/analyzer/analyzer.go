package analyzer

import (
	"Nginx/internal/event"
	"context"
	"errors"
	"fmt"
	"maps"
	"time"
)

//控制分析窗口，时间分桶和错误样本数量

type Config struct {
	TimeZone       *time.Location
	Bucket         time.Duration
	From           time.Time
	To             time.Time
	SourceFormat   string
	MaxIssueSample int
}

// ParseIssue 保存分析结果中的错误样本
type ParseIssue struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// Analyzer 持有一次分析任务的全部计数状态
type Analyzer struct {
	cfg           Config
	ipCounts      map[string]uint64
	statusCounts  map[string]uint64
	pathCounts    map[string]uint64
	bucketCounts  map[string]uint64
	totalLines    uint64
	includedLines uint64
	filteredLines uint64
	invalidLines  uint64
	firstEvent    time.Time
	lastEvent     time.Time
	errorSample   []ParseIssue
}

// Snapshot Analyzer的可输出快照
type Snapshot struct {
	IPCounts      map[string]uint64
	StatusCounts  map[string]uint64
	PathCounts    map[string]uint64
	BucketCounts  map[string]uint64
	TotalLines    uint64
	ParsedLines   uint64
	IncludedLines uint64
	FilteredLines uint64
	InvalidLines  uint64
	FirstEvent    time.Time
	LastEvent     time.Time
	Bucket        time.Duration
	Location      *time.Location
	TimeZone      string
	SourceFormat  string
	GenerateAt    time.Time
	ErrorSample   []ParseIssue
}

// New 创建分析器并校验时间桶和过滤窗口
func New(cfg Config) (*Analyzer, error) {
	if cfg.TimeZone == nil {
		cfg.TimeZone = time.UTC
	}
	if err := ValidateBucket(cfg.Bucket); err != nil {
		return nil, err
	}
	if !cfg.From.IsZero() && !cfg.To.IsZero() && !cfg.From.After(cfg.To) {
		return nil, errors.New("开始时间不能晚于结束时间！")
	}
	if cfg.MaxIssueSample <= 0 {
		cfg.MaxIssueSample = 10
	}
	return &Analyzer{
		cfg:          cfg,
		ipCounts:     make(map[string]uint64),
		statusCounts: make(map[string]uint64),
		pathCounts:   make(map[string]uint64),
		bucketCounts: make(map[string]uint64),
	}, nil
}
func (a *Analyzer) AddEvent(ev event.Event) {
	a.totalLines++
	if (!a.cfg.From.IsZero() && ev.Time.Before(a.cfg.From)) || (!a.cfg.To.IsZero() && ev.Time.After(a.cfg.To)) {
		a.filteredLines++
		return
	}
	a.includedLines++
	a.ipCounts[ev.IP.String()]++
	a.statusCounts[ev.StatusCode]++
	a.pathCounts[ev.Path]++
	bucket := bucketStart(ev.Time, a.cfg.Bucket, a.cfg.TimeZone)
	a.bucketCounts[bucket.Unix()]++
	//最早时间
	if a.firstEvent.IsZero() || ev.Time.After(a.lastEvent) {
		a.firstEvent = ev.Time
	}
	//最晚时间
	if a.lastEvent.IsZero() || ev.Time.After(a.lastEvent) {
		a.lastEvent = ev.Time
	}
}

// AddParseError 记录无效日志
func (a *Analyzer) AddParseError(lineNumber int, err error) {
	a.totalLines++
	a.invalidLines++
	if len(a.errorSample) > a.cfg.MaxIssueSample {
		return
	}
	a.errorSample = append(a.errorSample, ParseIssue{
		Line:    lineNumber,
		Message: err.Error(),
	})
}

// Snapshot 深拷贝
func (a *Analyzer) Snapshot() Snapshot {
	return Snapshot{
		IPCounts:      maps.Clone(a.ipCounts),
		StatusCounts:  maps.Clone(a.statusCounts),
		PathCounts:    maps.Clone(a.pathCounts),
		BucketCounts:  maps.Clone(a.bucketCounts),
		TotalLines:    a.totalLines,
		ParsedLines:   a.includedLines + a.filteredLines,
		IncludedLines: a.includedLines,
		FilteredLines: a.filteredLines,
		InvalidLines:  a.invalidLines,
		FirstEvent:    a.firstEvent,
		LastEvent:     a.lastEvent,
		Bucket:        a.cfg.Bucket,
		Location:      a.cfg.TimeZone,
		TimeZone:      a.cfg.TimeZone.String(),
		SourceFormat:  a.cfg.SourceFormat,
		GenerateAt:    time.Now().In(a.cfg.TimeZone),
		ErrorSample:   append([]ParseIssue(nil), a.errorSample...),
	}
}
func ValidateBucket(bucket time.Duration) error {
	if bucket == 24*time.Hour {
		return nil
	}
	if bucket < time.Minute || bucket > 24*time.Hour {
		return fmt.Errorf("时间桶必须位于1m到24h之间。当前为%s", bucket)
	}
	if bucket%time.Minute != 0 {
		return fmt.Errorf("时间桶必须是整分钟，当前为%s", bucket)
	}
	if (24*time.Hour)%bucket != 0 {
		return fmt.Errorf("时间桶必须是能够整除一天，当前为%s", bucket)
	}
	return nil
}

// 计算事件所属事件桶的起始时刻
func bucketStart(t time.Time, bucket time.Duration, location *time.Location) time.Time {
	local := t.In(location)
	if bucket == 24*time.Hour {
		return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	}
	minutesIntoDay := local.Hour()*60 + local.Minute()
	bucketMinutes := int(bucket / time.Minute)
	startMinutes := (minutesIntoDay / bucketMinutes) * bucketMinutes
	return time.Date(local.Year(), local.Month(), local.Day(),
		startMinutes/60, startMinutes%60, 0, 0, location)
}

var _ = context.Canceled
