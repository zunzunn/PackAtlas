package scan

import "strings"

// parsePipfile reads top-level [packages] and [dev-packages] entries without
// evaluating Pipfile expressions or resolving VCS references.
func parsePipfile(data []byte) ([]Dependency, error) {
	sections := tomlSections(data)
	var out []Dependency
	for _, group := range []string{"packages", "dev-packages"} {
		for name, raw := range tomlKeys(sections[group]) {
			version := unquote(raw)
			if strings.HasPrefix(version, "{") {
				version = ""
			}
			out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: group})
		}
	}
	return out, nil
}
