package scan

import (
	"bufio"
	"bytes"
	"strings"
)

// parsePubspec reads only the top-level dependency sections of pubspec.yaml.
// Nested git/path/sdk details are represented with an empty version.
func parsePubspec(data []byte) ([]Dependency, error) {
	var out []Dependency
	section := ""
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent == 0 {
			section = ""
			switch trimmed {
			case "dependencies:", "dev_dependencies:", "dependency_overrides:":
				section = strings.TrimSuffix(trimmed, ":")
			}
			continue
		}
		if section == "" || indent != 2 {
			continue
		}
		name, raw, ok := strings.Cut(trimmed, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" || strings.HasPrefix(name, "-") {
			continue
		}
		version := strings.TrimSpace(strings.SplitN(raw, " #", 2)[0])
		if len(version) >= 2 && (version[0] == '\'' && version[len(version)-1] == '\'' || version[0] == '"' && version[len(version)-1] == '"') {
			version = version[1 : len(version)-1]
		}
		out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: section})
	}
	return out, scanner.Err()
}
