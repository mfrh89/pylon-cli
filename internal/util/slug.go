package util

import (
	"strings"
	"unicode"
)

func MakeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "untitled"
	}

	var sb strings.Builder
	prevDash := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			sb.WriteByte('-')
			prevDash = true
		}
	}

	result := strings.Trim(sb.String(), "-")
	if result == "" {
		return "untitled"
	}
	if len(result) > 80 {
		result = result[:80]
		result = strings.TrimRight(result, "-")
	}
	return result
}

func MakeKey(name string) string {
	var sb strings.Builder
	count := 0
	for _, r := range strings.ToUpper(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
			count++
			if count >= 10 {
				break
			}
		}
	}
	result := sb.String()
	if len(result) < 2 {
		result = "PRJ"
	}
	return result
}
