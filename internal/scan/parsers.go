package scan

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"regexp"
	"strings"
)

func parsePackageJSON(data []byte) ([]Dependency, error) {
	var doc struct {
		Dependencies map[string]string `json:"dependencies"`
		Dev          map[string]string `json:"devDependencies"`
		Optional     map[string]string `json:"optionalDependencies"`
		Peer         map[string]string `json:"peerDependencies"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var out []Dependency
	for _, group := range []struct {
		name string
		deps map[string]string
	}{
		{"dependencies", doc.Dependencies}, {"devDependencies", doc.Dev},
		{"optionalDependencies", doc.Optional}, {"peerDependencies", doc.Peer},
	} {
		for name, version := range group.deps {
			out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: group.name})
		}
	}
	return out, nil
}

func parseComposer(data []byte) ([]Dependency, error) {
	var doc struct {
		Require map[string]string `json:"require"`
		Dev     map[string]string `json:"require-dev"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var out []Dependency
	for name, version := range doc.Require {
		if name != "php" && !strings.HasPrefix(name, "ext-") {
			out = append(out, Dependency{name, version, true, "require"})
		}
	}
	for name, version := range doc.Dev {
		out = append(out, Dependency{name, version, true, "require-dev"})
	}
	return out, nil
}

var requirementName = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)(?:\[[^]]+\])?\s*(.*)$`)

func parseRequirements(data []byte) ([]Dependency, error) {
	var out []Dependency
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := strings.TrimSpace(strings.SplitN(s.Text(), "#", 2)[0])
		if line == "" || strings.HasPrefix(line, "-") || strings.HasPrefix(line, "git+") {
			continue
		}
		parts := requirementName.FindStringSubmatch(line)
		if parts == nil {
			continue
		}
		out = append(out, Dependency{Name: parts[1], Version: strings.TrimSpace(parts[2]), Direct: true, Group: "requirements"})
	}
	return out, s.Err()
}

var goRequire = regexp.MustCompile(`^([A-Za-z0-9_.~/-]+)\s+(v[^\s]+)`)

func parseGoMod(data []byte) ([]Dependency, error) {
	var out []Dependency
	inBlock := false
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "require (" {
			inBlock = true
			continue
		}
		if inBlock && line == ")" {
			inBlock = false
			continue
		}
		if !inBlock {
			if !strings.HasPrefix(line, "require ") {
				continue
			}
			line = strings.TrimSpace(strings.TrimPrefix(line, "require "))
		}
		indirect := strings.Contains(line, "// indirect")
		parts := goRequire.FindStringSubmatch(line)
		if parts != nil {
			out = append(out, Dependency{Name: parts[1], Version: parts[2], Direct: !indirect, Group: "require"})
		}
	}
	return out, s.Err()
}

var gemCall = regexp.MustCompile(`^\s*gem\s*\(?\s*['"]([^'"]+)['"]\s*(?:,\s*['"]([^'"]+)['"])?`)

func parseGemfile(data []byte) ([]Dependency, error) {
	var out []Dependency
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		parts := gemCall.FindStringSubmatch(s.Text())
		if parts != nil {
			out = append(out, Dependency{Name: parts[1], Version: parts[2], Direct: true, Group: "gem"})
		}
	}
	return out, s.Err()
}

type pomDocument struct {
	Dependencies []pomDependency `xml:"dependencies>dependency"`
}
type pomDependency struct {
	Group    string `xml:"groupId"`
	Artifact string `xml:"artifactId"`
	Version  string `xml:"version"`
	Scope    string `xml:"scope"`
}

func parsePom(data []byte) ([]Dependency, error) {
	var doc pomDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var out []Dependency
	for _, d := range doc.Dependencies {
		if d.Group == "" || d.Artifact == "" {
			continue
		}
		scope := d.Scope
		if scope == "" {
			scope = "compile"
		}
		out = append(out, Dependency{Name: d.Group + ":" + d.Artifact, Version: d.Version, Direct: true, Group: scope})
	}
	return out, nil
}

func parsePyproject(data []byte) ([]Dependency, error) {
	sections := tomlSections(data)
	var out []Dependency
	for _, raw := range tomlArray(sections["project"], "dependencies") {
		name, version := splitPythonRequirement(raw)
		if name != "" {
			out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: "dependencies"})
		}
	}
	for section, text := range sections {
		if strings.HasPrefix(section, "project.optional-dependencies.") {
			group := strings.TrimPrefix(section, "project.optional-dependencies.")
			for _, raw := range tomlArray(text, "dependencies") {
				name, version := splitPythonRequirement(raw)
				if name != "" {
					out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: group})
				}
			}
		}
		if section == "project.optional-dependencies" || section == "dependency-groups" {
			for key := range tomlKeys(text) {
				for _, raw := range tomlArray(text, key) {
					name, version := splitPythonRequirement(raw)
					if name != "" {
						out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: key})
					}
				}
			}
		}
		if strings.HasPrefix(section, "tool.poetry.dependencies") || strings.HasPrefix(section, "tool.poetry.group.") && strings.HasSuffix(section, ".dependencies") {
			group := "dependencies"
			if strings.HasPrefix(section, "tool.poetry.group.") {
				group = strings.TrimSuffix(strings.TrimPrefix(section, "tool.poetry.group."), ".dependencies")
			}
			for key, value := range tomlKeys(text) {
				if strings.EqualFold(key, "python") {
					continue
				}
				out = append(out, Dependency{Name: key, Version: unquote(value), Direct: true, Group: group})
			}
		}
	}
	return out, nil
}

func splitPythonRequirement(raw string) (string, string) {
	parts := requirementName.FindStringSubmatch(strings.TrimSpace(raw))
	if parts == nil {
		return "", ""
	}
	return parts[1], strings.TrimSpace(parts[2])
}

func parseCargo(data []byte) ([]Dependency, error) {
	sections := tomlSections(data)
	var out []Dependency
	for section, body := range sections {
		for _, prefix := range []string{"dependencies.", "dev-dependencies.", "build-dependencies."} {
			if strings.HasPrefix(section, prefix) {
				name := strings.TrimPrefix(section, prefix)
				version := unquote(tomlKeys(body)["version"])
				out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: strings.TrimSuffix(prefix, ".")})
			}
		}
		group := ""
		if section == "dependencies" || section == "dev-dependencies" || section == "build-dependencies" {
			group = section
		}
		if strings.HasSuffix(section, ".dependencies") || strings.HasSuffix(section, ".dev-dependencies") || strings.HasSuffix(section, ".build-dependencies") {
			group = section
		}
		if group == "" {
			continue
		}
		for key, value := range tomlKeys(body) {
			version := unquote(value)
			if strings.HasPrefix(value, "{") {
				version = ""
				if parts := regexp.MustCompile(`\bversion\s*=\s*['"]([^'"]+)['"]`).FindStringSubmatch(value); parts != nil {
					version = parts[1]
				}
			}
			out = append(out, Dependency{Name: key, Version: version, Direct: true, Group: group})
		}
	}
	return out, nil
}

// These helpers parse the small, relevant subset of TOML manifest syntax.
// They intentionally do not claim to validate entire TOML documents.
func tomlSections(data []byte) map[string]string {
	sections := map[string]string{}
	section := ""
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.Trim(line, "[]")
			continue
		}
		sections[section] += line + "\n"
	}
	return sections
}

var keyValue = regexp.MustCompile(`^([A-Za-z0-9_.-]+)\s*=\s*(.*)$`)

func tomlKeys(body string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(body, "\n") {
		parts := keyValue.FindStringSubmatch(line)
		if parts != nil {
			out[parts[1]] = strings.TrimSpace(parts[2])
		}
	}
	return out
}

func tomlArray(body, key string) []string {
	assignment := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(key) + `\s*=\s*`)
	loc := assignment.FindStringIndex(body)
	if loc == nil {
		return nil
	}
	rest := strings.TrimSpace(body[loc[1]:])
	if !strings.HasPrefix(rest, "[") {
		return nil
	}
	var items []string
	start := 1
	quote := byte(0)
	for i := 1; i < len(rest); i++ {
		switch {
		case quote != 0:
			if rest[i] == quote && (i == 0 || rest[i-1] != '\\') {
				quote = 0
			}
		case rest[i] == '\'' || rest[i] == '"':
			quote = rest[i]
		case rest[i] == ',':
			items = append(items, rest[start:i])
			start = i + 1
		case rest[i] == ']':
			items = append(items, rest[start:i])
			i = len(rest)
		}
	}
	var out []string
	for _, item := range items {
		item = unquote(strings.TrimSpace(item))
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func unquote(value string) string {
	value = strings.TrimSpace(strings.SplitN(value, "#", 2)[0])
	if len(value) >= 2 && (value[0] == '\'' && value[len(value)-1] == '\'' || value[0] == '"' && value[len(value)-1] == '"') {
		return value[1 : len(value)-1]
	}
	return value
}
