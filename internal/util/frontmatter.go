package util

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var frontmatterRE = regexp.MustCompile(`(?s)^\s*---\n(.*?)\n---\n?(.*)$`)

func ParseFrontmatter(content string) (map[string]string, string, error) {
	matches := frontmatterRE.FindStringSubmatch(content)
	if matches == nil {
		return nil, content, nil
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal([]byte(matches[1]), &raw); err != nil {
		return nil, content, err
	}

	fields := make(map[string]string)
	for k, v := range raw {
		fields[k] = toString(v)
	}

	body := matches[2]
	return fields, body, nil
}

func RenderFrontmatter(fields map[string]string, body string) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	for k, v := range fields {
		sb.WriteString(k)
		sb.WriteString(": ")
		sb.WriteString(escapeYAMLValue(v))
		sb.WriteString("\n")
	}
	sb.WriteString("---\n")
	sb.WriteString(body)
	return sb.String()
}

func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return fmt.Sprintf("%d", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case nil:
		return ""
	default:
		b, _ := yaml.Marshal(val)
		return strings.TrimSpace(string(b))
	}
}

func escapeYAMLValue(v string) string {
	if v == "" {
		return `""`
	}
	if strings.ContainsAny(v, ":#{}[]&*!|>'\"`,") || strings.HasPrefix(v, " ") || strings.HasSuffix(v, " ") {
		return `"` + strings.ReplaceAll(v, `"`, `\"`) + `"`
	}
	return v
}
