package parser

import (
	"fmt"
	"log"
)

type ErrorMode uint8

const (
	// Unparsed SVG elements are skipped.
	IgnoreErrorMode ErrorMode = iota
	// A warning is output when an unparsed SVG element is found.
	WarnErrorMode
	// An error is returned when an unparsed SVG element is found.
	StrictErrorMode
)

func HandleError(mode ErrorMode, originFmt string, args ...any) error {
	formatted := fmt.Sprintf(originFmt, args...)
	switch mode {
	case StrictErrorMode:
		return Error(formatted)
	case WarnErrorMode:
		log.Println(formatted)
	}
	return nil
}
