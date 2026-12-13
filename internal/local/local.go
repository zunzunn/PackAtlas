// Package local inventories packages present in project-local install directories.
// It never runs package managers or code from a project.
package local

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zunzunn/PackAtlas/internal/scan"
)

type Package struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
	Version   string `json:"version"`
}

// List reports package installations found in each project's node_modules or
// Python virtual environment. Other ecosystems currently return no packages.
func List(projects []scan.Project, root string) ([]Package, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var out []Package
	seen := map[string]bool{}
	for _, project := range projects {
		if project.Ecosystem != "npm" && project.Ecosystem != "python" && project.Ecosystem != "php" {
			continue
		}
		if filepath.IsAbs(project.Path) {
			return nil, errors.New("project path must be relative")
		}
		projectDir := filepath.Join(root, filepath.FromSlash(project.Path))
		rel, err := filepath.Rel(root, projectDir)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, errors.New("project path escapes root")
		}
		if linked, err := hasSymlinkComponent(root, rel); err != nil {
			return nil, err
		} else if linked {
			continue
		}
		var packages []Package
		if project.Ecosystem == "npm" {
			packages, err = listNPM(project.Path, projectDir)
		} else if project.Ecosystem == "python" {
			packages, err = listPython(project.Path, projectDir)
		} else {
			packages, err = listComposer(project.Path, projectDir)
		}
		if err != nil {
			return nil, err
		}
		for _, pkg := range packages {
			key := pkg.Project + "\x00" + pkg.Ecosystem + "\x00" + pkg.Name + "\x00" + pkg.Version
			if !seen[key] {
				seen[key] = true
				out = append(out, pkg)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Project != out[j].Project {
			return out[i].Project < out[j].Project
		}
		if out[i].Ecosystem != out[j].Ecosystem {
			return out[i].Ecosystem < out[j].Ecosystem
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Version < out[j].Version
	})
	return out, nil
}

func listNPM(project, dir string) ([]Package, error) {
	modules := filepath.Join(dir, "node_modules")
	if linked, err := isSymlink(modules); err != nil {
		return nil, err
	} else if linked {
		return nil, nil
	}
	entries, err := os.ReadDir(modules)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Package
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if strings.HasPrefix(entry.Name(), "@") {
			if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			scoped, err := os.ReadDir(filepath.Join(modules, entry.Name()))
			if err != nil {
				return nil, err
			}
			for _, child := range scoped {
				path, allowed, err := safeNodePackage(modules, filepath.Join(modules, entry.Name(), child.Name()))
				if err != nil {
					return nil, err
				}
				if !allowed {
					continue
				}
				pkg, ok, err := npmPackage(project, path)
				if err != nil {
					return nil, err
				}
				if ok {
					out = append(out, pkg)
				}
			}
			continue
		}
		path, allowed, err := safeNodePackage(modules, filepath.Join(modules, entry.Name()))
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		pkg, ok, err := npmPackage(project, path)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, pkg)
		}
	}
	return out, nil
}

// safeNodePackage follows a package symlink only when it resolves inside the
// project's own node_modules tree, as pnpm installations commonly do.
func safeNodePackage(modules, candidate string) (string, bool, error) {
	canonicalModules, err := filepath.EvalSymlinks(modules)
	if err != nil {
		return "", false, err
	}
	resolved, err := filepath.EvalSymlinks(candidate)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	rel, err := filepath.Rel(canonicalModules, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, nil
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", false, err
	}
	return resolved, info.IsDir(), nil
}

func npmPackage(project, path string) (Package, bool, error) {
	manifest := filepath.Join(path, "package.json")
	if linked, err := isSymlink(manifest); err != nil {
		return Package{}, false, err
	} else if linked {
		return Package{}, false, nil
	}
	data, err := os.ReadFile(manifest)
	if errors.Is(err, os.ErrNotExist) {
		return Package{}, false, nil
	}
	if err != nil {
		return Package{}, false, err
	}
	var doc struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return Package{}, false, err
	}
	if doc.Name == "" {
		return Package{}, false, nil
	}
	return Package{Project: project, Ecosystem: "npm", Name: doc.Name, Version: doc.Version}, true, nil
}

func listPython(project, dir string) ([]Package, error) {
	var out []Package
	for _, base := range []string{filepath.Join(dir, ".venv"), filepath.Join(dir, "venv")} {
		if linked, err := isSymlink(base); err != nil {
			return nil, err
		} else if linked {
			continue
		}
		for _, parent := range []string{filepath.Join(base, "lib"), filepath.Join(base, "lib64")} {
			if linked, err := isSymlink(parent); err != nil {
				return nil, err
			} else if linked {
				continue
			}
			versions, err := os.ReadDir(parent)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			for _, version := range versions {
				if !version.IsDir() || version.Type()&os.ModeSymlink != 0 || !strings.HasPrefix(version.Name(), "python") {
					continue
				}
				packages, err := sitePackages(project, filepath.Join(parent, version.Name(), "site-packages"))
				if err != nil {
					return nil, err
				}
				out = append(out, packages...)
			}
		}
		packages, err := sitePackages(project, filepath.Join(base, "Lib", "site-packages"))
		if err != nil {
			return nil, err
		}
		out = append(out, packages...)
	}
	return out, nil
}

func sitePackages(project, site string) ([]Package, error) {
	if linked, err := isSymlink(site); err != nil {
		return nil, err
	} else if linked {
		return nil, nil
	}
	entries, err := os.ReadDir(site)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Package
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(entry.Name(), ".dist-info") {
			continue
		}
		metadata := filepath.Join(site, entry.Name(), "METADATA")
		if linked, err := isSymlink(metadata); err != nil {
			return nil, err
		} else if linked {
			continue
		}
		data, err := os.ReadFile(metadata)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		name, version := metadataNameVersion(data)
		if name != "" {
			out = append(out, Package{Project: project, Ecosystem: "python", Name: name, Version: version})
		}
	}
	return out, nil
}

func isSymlink(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.Mode()&os.ModeSymlink != 0, nil
}

func hasSymlinkComponent(root, relative string) (bool, error) {
	current := root
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		linked, err := isSymlink(current)
		if err != nil {
			return false, err
		}
		if linked {
			return true, nil
		}
	}
	return false, nil
}

func metadataNameVersion(data []byte) (string, string) {
	name, version := "", ""
	s := bufio.NewScanner(strings.NewReader(string(data)))
	for s.Scan() {
		line := s.Text()
		if line == "" {
			break
		}
		if strings.HasPrefix(line, "Name: ") {
			name = strings.TrimSpace(strings.TrimPrefix(line, "Name: "))
		}
		if strings.HasPrefix(line, "Version: ") {
			version = strings.TrimSpace(strings.TrimPrefix(line, "Version: "))
		}
		if name != "" && version != "" {
			break
		}
	}
	return name, version
}
