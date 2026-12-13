package scan

import (
	"bufio"
	"bytes"
	"strings"
)

func parseSetupCfg(data []byte) ([]Dependency, error) {
	var out []Dependency
	section, key := "", ""
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = strings.ToLower(strings.Trim(trimmed, "[]"))
			key = ""
			continue
		}
		indented := len(line) > 0 && (line[0] == ' ' || line[0] == '\t')
		if !indented {
			name, value, ok := strings.Cut(trimmed, "=")
			if !ok {
				key = ""
				continue
			}
			name = strings.TrimSpace(name)
			key = ""
			if section == "options" && strings.EqualFold(name, "install_requires") {
				key = "dependencies"
			}
			if section == "options.extras_require" {
				key = name
			}
			if key != "" {
				appendSetupRequirement(&out, value, key)
			}
			continue
		}
		if key != "" {
			appendSetupRequirement(&out, trimmed, key)
		}
	}
	return out, scanner.Err()
}

func appendSetupRequirement(out *[]Dependency, line, group string) {
	line = strings.TrimSpace(strings.SplitN(line, " #", 2)[0])
	if line == "" || strings.HasPrefix(line, "-") {
		return
	}
	parts := requirementName.FindStringSubmatch(line)
	if parts == nil {
		return
	}
	*out = append(*out, Dependency{Name: parts[1], Version: strings.TrimSpace(parts[2]), Direct: true, Group: group})
}
