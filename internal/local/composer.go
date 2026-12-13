package local

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type composerPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func listComposer(project, dir string) ([]Package, error) {
	vendor := filepath.Join(dir, "vendor")
	metadata := filepath.Join(vendor, "composer", "installed.json")
	for _, path := range []string{vendor, filepath.Join(vendor, "composer"), metadata} {
		linked, err := isSymlink(path)
		if err != nil {
			return nil, err
		}
		if linked {
			return nil, nil
		}
	}
	data, err := os.ReadFile(metadata)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var packages []composerPackage
	if len(bytes.TrimSpace(data)) > 0 && bytes.TrimSpace(data)[0] == '[' {
		if err := json.Unmarshal(data, &packages); err != nil {
			return nil, err
		}
	} else {
		var doc struct {
			Packages []composerPackage `json:"packages"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, err
		}
		packages = doc.Packages
	}
	out := make([]Package, 0, len(packages))
	for _, pkg := range packages {
		if pkg.Name == "" {
			continue
		}
		out = append(out, Package{Project: project, Ecosystem: "php", Name: pkg.Name, Version: pkg.Version})
	}
	return out, nil
}
