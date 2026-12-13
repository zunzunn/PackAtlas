package scan

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// parseRequirementsFile expands local includes into the owning requirements
// manifest. It stays inside the scan root and refuses symlinked include paths.
func parseRequirementsFile(root, path string) ([]Dependency, error) {
	visited := map[string]bool{}
	visiting := map[string]bool{}
	var result []Dependency
	var visit func(string) error
	visit = func(path string) error {
		path = filepath.Clean(path)
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("requirements include escapes scan root: %s", path)
		}
		if visiting[path] {
			return fmt.Errorf("requirements include cycle at %s", rel)
		}
		if visited[path] {
			return nil
		}
		if linked, err := pathHasSymlink(root, rel); err != nil {
			return err
		} else if linked {
			return fmt.Errorf("requirements include is symlinked: %s", rel)
		}
		data, err := readManifest(path)
		if err != nil {
			return err
		}
		visiting[path] = true
		defer delete(visiting, path)
		s := bufio.NewScanner(bytes.NewReader(data))
		for s.Scan() {
			line := strings.TrimSpace(strings.SplitN(s.Text(), "#", 2)[0])
			if line == "" {
				continue
			}
			if include, ok := requirementInclude(line); ok {
				if include == "" {
					return fmt.Errorf("empty requirements include in %s", rel)
				}
				include = strings.Trim(include, "\"'")
				if !filepath.IsAbs(include) {
					include = filepath.Join(filepath.Dir(path), include)
				}
				if err := visit(include); err != nil {
					return err
				}
				continue
			}
			if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "git+") {
				continue
			}
			parts := requirementName.FindStringSubmatch(line)
			if parts != nil {
				result = append(result, Dependency{Name: parts[1], Version: strings.TrimSpace(parts[2]), Direct: true, Group: "requirements"})
			}
		}
		if err := s.Err(); err != nil {
			return err
		}
		visited[path] = true
		return nil
	}
	if err := visit(path); err != nil {
		return nil, err
	}
	return result, nil
}

func requirementInclude(line string) (string, bool) {
	for _, prefix := range []string{"--requirement=", "--requirement ", "-r ", "-r"} {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix)), true
		}
	}
	return "", false
}

func pathHasSymlink(root, relative string) (bool, error) {
	current := root
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return false, err
		}
		if err != nil {
			return false, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return true, nil
		}
	}
	return false, nil
}
