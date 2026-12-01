package main

import (
	"Nginx/internal/app"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "loganalyzer :", err)
		os.Exit(1)
	}
}
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("loganalyzer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	inputPath := fs.String("file", "", "Nginx日志文件路径，支持.gz")
	format := fs.String("format", "nginx-combined", "日志格式")
	topN := fs.Int("top", 10, "每个排名维度返回前多少项")
	bucket := fs.Duration("bucket", time.Hour, "时间分桶大小。例如 1m,30m,1h,24h")
	timeZone := fs.String("tz", "Local", "统计计时区，例如 Asia/Shanghai")
	formRaw := fs.String("from", "", "开始时间，支持RFC33399或YYYY-MM-DD")
	toRaw := fs.String("to", "", "结束时间，支持 RFC3339 或 YYYY-MM-DD")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "用法")
		fmt.Fprintln(stderr, "loganalyzer-file access.log-tz Asia/Shanghai -bucket 1h -top 10")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "参数：")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return fmt.Errorf("解析命令行参数失败: %w", err)
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("存在未识别的参数：%s", strings.Join(fs.Args(), ""))
	}
	if *inputPath == "" {
		fs.Usage()
		return errors.New("-file 参数不能为空")
	}
	if *topN < 1 || *topN > 1000 {
		return errors.New("-topN 必须位于1~1000之间")
	}
	location, err := loadLocation(*timeZone)
	if err != nil {
		return err
	}
	from, err := parseBoundary(*formRaw, false, location)
	if err != nil {
		return fmt.Errorf("解析 -from失败：%w", err)
	}
	to, err := parseBoundary(*toRaw, true, location)
	if err != nil {
		return fmt.Errorf("解析 -to 失败：%w", err)
	}
	if !from.IsZero() && !to.IsZero() && from.After(to) {
		return errors.New("开始时间不能晚于结束时间")
	}
	return app.Run(context.Background(), app.Options{
		InputPath: *inputPath,
		Format:    *format,
		TopN:      *topN,
		Bucket:    *bucket,
		Location:  location,
		From:      from,
		To:        to,
	}, stdout)
}
func loadLocation(name string) (*time.Location, error) {
	if name == "" || strings.EqualFold(name, "local") {
		return time.Local, nil
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("加载时区 %q 失败：%w", name, err)
	}
	return location, nil
}
func parseBoundary(raw string, end bool, location *time.Location) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return time.Time{}, nil
	}
	if value, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return value, nil
	}
	value, err := time.ParseInLocation("2006-01-02 ", raw, location)
	if err == nil {
		return time.Time{}, fmt.Errorf("时间格式应为RFC3339或YYYY-MM-DD: %w", err)
	}
	if end {
		value = value.AddDate(0, 0, 1).Add(-time.Nanosecond)
	}
	return value, nil
}
