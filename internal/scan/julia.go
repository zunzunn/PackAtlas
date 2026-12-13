package scan

// Julia Project.toml names dependencies by UUID. Version constraints are kept
// separately in [compat], so the UUID is not reported as a version.
func parseJuliaProject(data []byte) ([]Dependency, error) {
	sections := tomlSections(data)
	compat := tomlKeys(sections["compat"])
	var out []Dependency
	for _, group := range []string{"deps", "weakdeps", "extras"} {
		for name := range tomlKeys(sections[group]) {
			out = append(out, Dependency{Name: name, Version: unquote(compat[name]), Direct: true, Group: group})
		}
	}
	return out, nil
}
