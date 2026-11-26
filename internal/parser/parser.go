package parser

import (
	"Nginx/internal/event"
)

type LineParser interface {
	ParseLine(line string, lineNumber int) (event.Event, error)
}
