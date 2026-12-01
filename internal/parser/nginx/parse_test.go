package nginx

import (
	"errors"
	"testing"
	"time"
)

func TestParseLine(t *testing.T) {
	parser := New()
	line := `203.0.113.8 - - [11/Nov/2026:14:32:05 +0800] "GET /api/users?id=42 HTTP/1.1" 200 512 "-" "Mozilla/5.0"`
	ev, err := parser.ParseLine(line, 7)
	if err != nil {
		t.Fatal("ParseLine()返回错误“%v", err)
	}
	if ev.IP.String() != "203.0.113.8" {
		t.Fatal("IP = %s,期望203.0.113.8", ev.IP)
	}
	if ev.Path != "/api/users" {
		t.Fatal("Path=%s,期望 /api/users", ev.Path)
	}
	if ev.Method != "GET" {
		t.Fatal("Method= %s,期望GET", ev.Method)
	}
	if ev.StatusCode != 200 {
		t.Fatal("StatusCode =%d,期望 200", ev.StatusCode)
	}
	if ev.Bytes != 512 {
		t.Fatal("Bytes = %d ,期望512", ev.Bytes)
	}
	if ev.LineNumber != 7 {
		t.Fatal("LineNumber = %d,期望7", ev.LineNumber)
	}
	if got := ev.Time.UTC().Format(time.RFC3339); got != "2026-11-11T06 :32:05z" {
		t.Fatal("Time = %s", got)
	}
}
func TestParseLineAcceptsDathBytes(t *testing.T) {
	parser := New()
	line := `2001:db8::1 - - [11/Now/2026:14:32:05 +0800]"GET/HTTP/1.1"200 - "-" "curl"`
	ev, err := parser.ParseLine(line, 1)
	if err != nil {
		t.Fatal("Parserline() 返回错误 ：%v", err)
	}
	if ev.Bytes != 0 {
		t.Fatal("Bytes = %d,期望 0", ev.Bytes)
	}
}
func TestParseLineRejectsMalformedInput(t *testing.T) {
	parser := New()
	tests := []struct {
		name string
		line string
	}{
		{
			name: "非法 IP",
			line: `not-an-ip - - [11/Nov/2026:14:32:05 +0800] "GET / HTTP/1.1" 200 1 "-" "ua"`,
		},
		{
			name: "非法时间",
			line: `203.0.113.8 - - [bad-time] "GET / HTTP/1.1" 200 1 "-" "ua"`,
		},
		{
			name: "非法状态码",
			line: `203.0.113.8 - - [11/Nov/2026:14:32:05 +0800] "GET / HTTP/1.1" 999 1 "-" "ua"`,
		},
		{
			name: "请求行缺字段",
			line: `203.0.113.8 - - [11/Nov/2026:14:32:05 +0800] "GET" 200 1 "-" "ua"`,
		},
		{
			name: "非法 URL",
			line: `203.0.113.8 - - [11/Nov/2026:14:32:05 +0800] "GET /bad%zz HTTP/1.1" 200 1 "-" "ua"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.ParseLine(tt.line, 3)
			if err == nil {
				t.Fatal("期望返回错误，实际没有")
			}
			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatal("错误类型 =%T,期望 *ParseError", err)
			}
			if parseErr.Line != 3 {
				t.Fatal("错误行数 = %d ,期望 3", parseErr.Line)
			}
		})
	}
}
