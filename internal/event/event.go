package event

import (
	"net/netip"
	"time"
)

type Event struct {
	Time       time.Time
	IP         netip.Addr
	Method     string
	Protocol   string
	Path       string
	StatusCode string
	Bytes      int64
	LineNumber int
}
