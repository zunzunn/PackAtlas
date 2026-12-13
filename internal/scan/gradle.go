package scan

import (
	"bufio"
	"bytes"
	"regexp"
	"strings"
)

var gradleDependency = regexp.MustCompile(`^\s*(implementation|api|compileOnly|runtimeOnly|testImplementation|testRuntimeOnly|kapt|annotationProcessor)\s*(?:\(\s*)?['"]([^'"]+)['"]`)

// parseGradle recognizes literal Maven coordinates in common Gradle dependency
// declarations. Version catalogs, variables, and computed expressions cannot
// be resolved without executing project code, so they are left out.
func parseGradle(data []byte) ([]Dependency, error) {
	var out []Dependency
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "//") {
			continue
		}
		match := gradleDependency.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		parts := strings.SplitN(match[2], ":", 3)
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		version := ""
		if len(parts) == 3 {
			version = parts[2]
		}
		out = append(out, Dependency{Name: parts[0] + ":" + parts[1], Version: version, Direct: true, Group: match[1]})
	}
	return out, scanner.Err()
}
