package util

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func TruncateVisible(s string, width int) string {
	return ansi.Truncate(s, width, "")
}

func PadVisible(s string, width int) string {
	visibleWidth := ansi.StringWidth(s)
	if visibleWidth >= width {
		return s
	}
	return s + strings.Repeat(" ", width-visibleWidth)
}

func StripANSI(s string) string {
	return ansi.Strip(s)
}
