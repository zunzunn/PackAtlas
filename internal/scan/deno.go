package scan

import (
	"bytes"
	"encoding/json"
	"strings"
)

func parseDeno(data []byte) ([]Dependency, error) {
	clean := stripJSONComments(data)
	clean = stripJSONTrailingCommas(clean)
	var doc struct {
		Imports map[string]string            `json:"imports"`
		Scopes  map[string]map[string]string `json:"scopes"`
	}
	if err := json.Unmarshal(clean, &doc); err != nil {
		return nil, err
	}
	var out []Dependency
	for _, value := range doc.Imports {
		if dep, ok := denoImport(value, "imports"); ok {
			out = append(out, dep)
		}
	}
	for scope, imports := range doc.Scopes {
		for _, value := range imports {
			if dep, ok := denoImport(value, "scope:"+scope); ok {
				out = append(out, dep)
			}
		}
	}
	return out, nil
}

func denoImport(value, group string) (Dependency, bool) {
	ecosystem := ""
	for _, prefix := range []string{"npm:", "jsr:"} {
		if strings.HasPrefix(value, prefix) {
			ecosystem = prefix
			value = strings.TrimPrefix(value, prefix)
			break
		}
	}
	if ecosystem == "" {
		return Dependency{}, false
	}
	name := value
	version := ""
	start := 0
	if strings.HasPrefix(value, "@") {
		start = 1
	}
	if at := strings.LastIndex(value[start:], "@"); at >= 0 {
		at += start
		name = value[:at]
		version = value[at+1:]
	}
	if slash := strings.Index(version, "/"); slash >= 0 {
		version = version[:slash]
	}
	if slash := strings.Index(name, "/"); slash >= 0 && !strings.HasPrefix(name, "@") {
		name = name[:slash]
	}
	if name == "" {
		return Dependency{}, false
	}
	return Dependency{Name: name, Version: version, Direct: true, Group: group + ":" + strings.TrimSuffix(ecosystem, ":")}, true
}

func stripJSONComments(data []byte) []byte {
	out := append([]byte(nil), data...)
	inString, escaped := false, false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '/' && i+1 < len(out) && out[i+1] == '/' {
			for i < len(out) && out[i] != '\n' {
				out[i] = ' '
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(out) && out[i+1] == '*' {
			out[i] = ' '
			out[i+1] = ' '
			i += 2
			for i+1 < len(out) && !(out[i] == '*' && out[i+1] == '/') {
				if out[i] != '\n' {
					out[i] = ' '
				}
				i++
			}
			if i+1 < len(out) {
				out[i] = ' '
				out[i+1] = ' '
				i++
			}
		}
	}
	return out
}

func stripJSONTrailingCommas(data []byte) []byte {
	out := append([]byte(nil), data...)
	inString, escaped := false, false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\n' || out[j] == '\r' || out[j] == '\t') {
				j++
			}
			if j < len(out) && (out[j] == '}' || out[j] == ']') {
				out[i] = ' '
			}
		}
	}
	return bytes.TrimSpace(out)
}
