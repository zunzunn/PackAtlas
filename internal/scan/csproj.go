package scan

import (
	"encoding/xml"
	"strings"
)

type csProject struct {
	References []csReference `xml:"ItemGroup>PackageReference"`
}

type csReference struct {
	Include          string `xml:"Include,attr"`
	Update           string `xml:"Update,attr"`
	VersionAttribute string `xml:"Version,attr"`
	VersionElement   string `xml:"Version"`
}

func parseCSProj(data []byte) ([]Dependency, error) {
	var doc csProject
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var out []Dependency
	for _, ref := range doc.References {
		name := strings.TrimSpace(ref.Include)
		if name == "" {
			name = strings.TrimSpace(ref.Update)
		}
		if name == "" {
			continue
		}
		version := strings.TrimSpace(ref.VersionAttribute)
		if version == "" {
			version = strings.TrimSpace(ref.VersionElement)
		}
		out = append(out, Dependency{Name: name, Version: version, Direct: true, Group: "PackageReference"})
	}
	return out, nil
}
