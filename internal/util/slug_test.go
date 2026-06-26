package util

import (
	"testing"
)

func TestMakeSlug(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"Setup the database", "setup-the-database"},
		{"Fix: login bug!", "fix-login-bug"},
		{"  spaces  ", "spaces"},
		{"", "untitled"},
		{"   ", "untitled"},
		{"UPPER CASE", "upper-case"},
		{"multiple    spaces", "multiple-spaces"},
		{"special@#%chars", "special-chars"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := MakeSlug(tt.input)
			if got != tt.want {
				t.Errorf("MakeSlug(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMakeKey(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"My App", "MYAPP"},
		{"Acme Storefront", "ACMESTOREF"},
		{"py", "PY"},
		{"x", "PRJ"},
		{"", "PRJ"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := MakeKey(tt.input)
			if got != tt.want {
				t.Errorf("MakeKey(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
