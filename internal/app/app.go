package app

import (
	"Nginx/internal/analyzer"
	"Nginx/internal/event"
	"Nginx/internal/parser/nginx"
	"Nginx/internal/report"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const maxLogLineBytes = 10 * 1024 * 1024

type Options struct {
	InputPath string
	Format    string
	TopN      int
	Bucket    time.Duration
	Location  *time.Location
	From      time.Time
	To        time.Time
}

func Run(ctx context.Context, options Options, output io.Writer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if options.Location == nil {
		options.Location = time.UTC
	}
	if options.Bucket == 0 {
		options.Bucket = time.Hour
	}
	if options.TopN == 0 {
		options.TopN = 10
	}
	if options.TopN < 1 || options.TopN >= 1000 {
		return errors.New("TopN 必须在1~1000之间")
	}
	format := strings.ToLower(strings.TrimSpace(options.Format))
	if format == "" {
		format = "nginx-combined"
	}
	cfg := analyzer.Config{
		TimeZone:       options.Location,
		Bucket:         options.Bucket,
		From:           options.From,
		To:             options.To,
		SourceFormat:   format,
		MaxIssueSample: 10,
	}
	agg, err := analyzer.New(cfg)
	if err != nil {
		return fmt.Errorf("创建分析器失败: %w", err)
	}
	source, err := os.Open(options.InputPath)
	if err != nil {
		return err
	}
	defer source.Close()
	var lineParser interface {
		ParseLine(string, int) (event.Event, error)
	}
	switch format {
	case "nginx-combined":
		lineParser = nginx.New()
	default:
		return fmt.Errorf("不支持的日志格式%q", options.Format)
	}
	scanner := bufio.NewScanner(source)
	scanner.Buffer(make([]byte, 64*1024), maxLogLineBytes)
	lineNumber := 0
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("分析任务已取消: %w", err)
		}
		lineNumber++
		ev, parseErr := lineParser.ParseLine(scanner.Text(), lineNumber)
		if parseErr != nil {
			agg.AddParseError(lineNumber, parseErr)
			continue
		}
		agg.AddEvent(ev)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取日志失败: %w", err)
	}
	result := report.Build(agg.Snapshot(), options.TopN)
	if err := report.WriteJSON(output, result); err != nil {
		return err
	}
	return nil
}
func openLog(path string) (io.ReadCloser, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("日志文件路径不能为空")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件%q失败: %w", path, err)
	}
	if !strings.HasSuffix(strings.ToLower(path), ".gz") {
		return file, nil
	}
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("打开 gzip 日志失败: %w", err)
	}
	return &compoundReadCloser{
		Reader: gzipReader,
		closers: []io.Closer{
			gzipReader,
			file,
		},
	}, nil
}

type compoundReadCloser struct {
	io.Reader
	closers []io.Closer
}

func (c compoundReadCloser) Close() error {
	var closeErrors []error
	for _, closer := range c.closers {
		if closer == nil {
			continue
		}
		if err := closer.Close(); err != nil {
			closeErrors = append(closeErrors, err)
		}
	}
	return errors.Join(closeErrors...)
}
