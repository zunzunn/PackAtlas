package scan

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

func parseVcpkg(data []byte) ([]Dependency, error) {
	var doc struct {
		Dependencies []json.RawMessage `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var out []Dependency
	for _, raw := range doc.Dependencies {
		var name string
		if err := json.Unmarshal(raw, &name); err == nil {
			out = append(out, Dependency{Name: name, Direct: true, Group: "dependencies"})
			continue
		}
		var item struct {
			Name    string `json:"name"`
			Version string `json:"version>="`
		}
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, err
		}
		if item.Name != "" {
			out = append(out, Dependency{Name: item.Name, Version: item.Version, Direct: true, Group: "dependencies"})
		}
	}
	return out, nil
}

func parseConan(data []byte) ([]Dependency, error) {
	var out []Dependency
	section := ""
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.Trim(line, "[]"))
			continue
		}
		if section != "requires" && section != "tool_requires" {
			continue
		}
		ref := strings.Fields(line)[0]
		name, version, ok := strings.Cut(ref, "/")
		if !ok || name == "" {
			continue
		}
		out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: section})
	}
	return out, scanner.Err()
}
