package scan

import (
	"path"
	"regexp"
	"strings"
)

var swiftPackageCall = regexp.MustCompile(`\.package\s*\(`)
var swiftRemote = regexp.MustCompile(`\b(url|id)\s*:\s*"([^"\n]+)"`)
var swiftVersion = regexp.MustCompile(`\b(from|exact|branch|revision)\s*:\s*"([^"\n]+)"`)
var swiftVersionFunction = regexp.MustCompile(`\.(exact|branch|revision)\s*\(\s*"([^"\n]+)"`)

// parseSwiftPackage recognizes literal remote .package declarations. It does
// not evaluate Swift variables or custom manifest logic.
func parseSwiftPackage(data []byte) ([]Dependency, error) {
	source := stripSwiftComments(string(data))
	var out []Dependency
	for offset := 0; offset < len(source); {
		loc := swiftPackageCall.FindStringIndex(source[offset:])
		if loc == nil {
			break
		}
		open := offset + loc[1] - 1
		body, end, ok := swiftCallBody(source, open)
		if !ok {
			break
		}
		offset = end
		remote := swiftRemote.FindStringSubmatch(body)
		if remote == nil {
			continue
		}
		name := remote[2]
		if remote[1] == "url" {
			name = strings.TrimSuffix(path.Base(strings.TrimRight(strings.SplitN(strings.SplitN(name, "?", 2)[0], "#", 2)[0], "/")), ".git")
		}
		if name == "" || name == "." {
			continue
		}
		version := ""
		if match := swiftVersion.FindStringSubmatch(body); match != nil {
			version = match[2]
		}
		if version == "" {
			if match := swiftVersionFunction.FindStringSubmatch(body); match != nil {
				version = match[2]
			}
		}
		out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: "package"})
	}
	return out, nil
}

func swiftCallBody(source string, open int) (string, int, bool) {
	depth := 0
	inString, escaped := false, false
	for i := open; i < len(source); i++ {
		c := source[i]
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
		if c == '(' {
			depth++
		}
		if c == ')' {
			depth--
			if depth == 0 {
				return source[open+1 : i], i + 1, true
			}
		}
	}
	return "", len(source), false
}

func stripSwiftComments(source string) string {
	out := []byte(source)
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
			out[i], out[i+1] = ' ', ' '
			i += 2
			depth := 1
			for i < len(out) && depth > 0 {
				if i+1 < len(out) && out[i] == '/' && out[i+1] == '*' {
					out[i], out[i+1] = ' ', ' '
					depth++
					i += 2
					continue
				}
				if i+1 < len(out) && out[i] == '*' && out[i+1] == '/' {
					out[i], out[i+1] = ' ', ' '
					depth--
					i += 2
					continue
				}
				if out[i] != '\n' {
					out[i] = ' '
				}
				i++
			}
			i--
		}
	}
	return string(out)
}
