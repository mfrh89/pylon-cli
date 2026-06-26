package util

import (
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	input := `---
type: issue
id: ACME-1
title: Test issue
status: todo
---

# ACME-1 - Test issue

Body text here.`

	fields, body, err := ParseFrontmatter(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fields["type"] != "issue" {
		t.Errorf("type = %q, want %q", fields["type"], "issue")
	}
	if fields["id"] != "ACME-1" {
		t.Errorf("id = %q, want %q", fields["id"], "ACME-1")
	}
	if fields["status"] != "todo" {
		t.Errorf("status = %q, want %q", fields["status"], "todo")
	}

	if body == "" {
		t.Error("body should not be empty")
	}
}

func TestParseFrontmatter_NoFrontmatter(t *testing.T) {
	input := "# Just a title\n\nBody only."

	fields, body, err := ParseFrontmatter(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fields != nil {
		t.Errorf("fields should be nil, got %v", fields)
	}
	if body != input {
		t.Errorf("body should equal input")
	}
}

func TestRenderFrontmatter(t *testing.T) {
	fields := map[string]string{
		"type":   "issue",
		"id":     "ACME-1",
		"status": "todo",
	}
	body := "# ACME-1 - Test\n\nBody."

	result := RenderFrontmatter(fields, body)

	if result == "" {
		t.Fatal("result should not be empty")
	}

	parsedFields, parsedBody, err := ParseFrontmatter(result)
	if err != nil {
		t.Fatalf("round-trip parse failed: %v", err)
	}

	for k, v := range fields {
		if parsedFields[k] != v {
			t.Errorf("round-trip: %s = %q, want %q", k, parsedFields[k], v)
		}
	}

	if parsedBody != body {
		t.Errorf("round-trip body mismatch")
	}
}
