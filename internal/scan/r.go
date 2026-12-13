package scan

import (
	"bufio"
	"bytes"
	"strings"
)

// parseRDescription reads the standard Debian Control File style fields used
// by R DESCRIPTION files. It does not evaluate remotes or custom config fields.
func parseRDescription(data []byte) ([]Dependency, error) {
	fields := map[string]string{}
	current := ""
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := s.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			if current != "" {
				fields[current] += " " + strings.TrimSpace(line)
			}
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			current = ""
			continue
		}
		current = strings.TrimSpace(line[:colon])
		fields[current] = strings.TrimSpace(line[colon+1:])
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	var out []Dependency
	for _, group := range []string{"Depends", "Imports", "Suggests", "Enhances", "LinkingTo"} {
		for _, raw := range splitRDependencies(fields[group]) {
			name, version := parseRDependency(raw)
			if name == "" || name == "R" {
				continue
			}
			out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: group})
		}
	}
	return out, nil
}

func splitRDependencies(value string) []string {
	var out []string
	depth, start := 0, 0
	for i, c := range value {
		switch c {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(value[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(value[start:]))
	return out
}

func parseRDependency(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ""
	}
	if open := strings.IndexByte(raw, '('); open >= 0 {
		name := strings.TrimSpace(raw[:open])
		version := strings.TrimSpace(strings.TrimSuffix(raw[open+1:], ")"))
		return name, version
	}
	return raw, ""
}
