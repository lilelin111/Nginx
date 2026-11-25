package nginx

import (
	"Nginx/internal/event"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const timeLayout = "02/Jan/2006:15:04:05-0700"

var combinedPattern = regexp.MustCompile(
	`^(\S+)\s+\S+\s+\S+\s+\[([^\]]+)\]\s+"([^"]*)"\s+(\d{3})\s+(\S+)(\s+"([^"]*)"\s+"([^"]*)")?\s*$`,
)

// 无状态解析器，可以被多个解析任务复用
type Parser struct {
	pattern *regexp.Regexp
}
type ParseError struct {
	Line  int
	Filed string
	Err   error
}

func (e *ParseError) Error() string {
	if e.Filed == "" {
		return fmt.Sprintf("第%d行解析失败:%v", e.Line, e.Err)
	}
	return fmt.Sprintf("第%d行第%d段解析失败:%v", e.Line, e.Filed, e.Err)
}
func (e *ParseError) Unwrap() error {
	return e.Err
}

// 创建解析器
func New() *Parser {
	return &Parser{pattern: combinedPattern}
}
func (p *Parser) ParseLine(line string, lineNumber int) (event.Event, error) {
	maches := p.pattern.FindStringSubmatch(line)
	if maches == nil {
		return event.Event{}, &ParseError{
			Line:  lineNumber,
			Filed: "整行",
			Err:   errors.New("不符合Nginx combined 格式"),
		}
	}
	ip, err := netip.ParseAddr(maches[1])
	if err != nil {
		return event.Event{}, &ParseError{
			Line:  lineNumber,
			Filed: "remote_addr",
			Err:   err,
		}
	}
	eventATime, err := time.Parse(timeLayout, maches[2])
	if err != nil {
		return event.Event{}, &ParseError{
			Line:  lineNumber,
			Filed: "time_local",
			Err:   err,
		}
	}
	method, protocol, path, err := parseRequest(maches[3])
	if err != nil {
		return event.Event{}, &ParseError{
			Line:  lineNumber,
			Filed: "request",
			Err:   err,
		}
	}
	statusCode, err := strconv.Atoi(maches[4])
	if err != nil || statusCode < 100 || statusCode >= 600 {
		return event.Event{}, &ParseError{
			Line:  lineNumber,
			Filed: "status_code",
			Err:   fmt.Errorf("无效的HTTP的状态码%q", maches[4]),
		}
	}
	bytesSent, err := parseBytes(maches[5])
	if err != nil {
		return event.Event{}, &ParseError{
			Line:  lineNumber,
			Filed: "body_bytes_sent",
			Err:   err,
		}
	}
	return event.Event{
		Time:       eventATime,
		IP:         ip,
		Method:     method,
		Protocol:   protocol,
		Path:       path,
		StatusCode: statusCode,
		Bytes:      bytesSent,
		LineNumber: lineNumber,
	}, nil
}
func parseRequest(request string) (method string, protocol string, path string, err error) {
	parts := strings.SplitN(request, " ", 3)
	if len(parts) != 3 || parts[0] != "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("请求格式错误“%q", request)
	}
	method = parts[0]
	protocol = parts[1]
	parsedUrl, err := url.ParseRequestURI(parts[1])
	if err != nil {
		return "", "", "", fmt.Errorf("请求格式错误：%w", err)
	}
	path = parsedUrl.Path
	if path == "" {
		if parts[1] == "*" {
			path = "*"
		} else {
			path = "/"
		}
	}
	return method, protocol, path, nil
}
func parseBytes(raw string) (int64, error) {
	if raw == "_" {
		return 0, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("响应大小不是整数：%w", err)
	}
	if value < 0 {
		return 0, fmt.Errorf("响应大小不能为负数！%d", value)
	}
	return value, nil
}
