// Package bindings stores associations between local projects and env profiles.
package bindings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Binding struct {
	Project string `json:"project"`
	Profile string `json:"profile"`
}

type Store struct{ Path string }

func Default() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}, err
	}
	return Store{Path: filepath.Join(dir, "packatlas", "bindings.json")}, nil
}

func canonical(project string) (string, error) {
	path, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("project is not a directory")
	}
	return filepath.Clean(path), nil
}

func (s Store) List() ([]Binding, error) {
	info, err := os.Lstat(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return []Binding{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("bindings path is not a regular file")
	}
	if info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("bindings file permissions are too broad; expected 0600")
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	var bindings []Binding
	if err := json.Unmarshal(data, &bindings); err != nil {
		return nil, err
	}
	if bindings == nil {
		return nil, fmt.Errorf("bindings file must contain a JSON array")
	}
	seen := make(map[string]struct{}, len(bindings))
	for _, binding := range bindings {
		if !filepath.IsAbs(binding.Project) || filepath.Clean(binding.Project) != binding.Project || strings.TrimSpace(binding.Profile) == "" {
			return nil, fmt.Errorf("bindings file contains an invalid entry")
		}
		if _, duplicate := seen[binding.Project]; duplicate {
			return nil, fmt.Errorf("bindings file contains a duplicate project")
		}
		seen[binding.Project] = struct{}{}
	}
	sort.Slice(bindings, func(i, j int) bool { return bindings[i].Project < bindings[j].Project })
	return bindings, nil
}

func (s Store) Get(project string) (string, bool, error) {
	project, err := canonical(project)
	if err != nil {
		return "", false, err
	}
	bindings, err := s.List()
	if err != nil {
		return "", false, err
	}
	for _, binding := range bindings {
		if binding.Project == project {
			return binding.Profile, true, nil
		}
	}
	return "", false, nil
}

func (s Store) Set(project, profile string) error {
	project, err := canonical(project)
	if err != nil {
		return err
	}
	if profile == "" {
		return errors.New("profile name is empty")
	}
	bindings, err := s.List()
	if err != nil {
		return err
	}
	for i := range bindings {
		if bindings[i].Project == project {
			bindings[i].Profile = profile
			return s.write(bindings)
		}
	}
	return s.write(append(bindings, Binding{Project: project, Profile: profile}))
}

func (s Store) Remove(project string) error {
	project, err := filepath.Abs(project)
	if err != nil {
		return err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(project); resolveErr == nil {
		project = resolved
	}
	project = filepath.Clean(project)
	bindings, err := s.List()
	if err != nil {
		return err
	}
	next := make([]Binding, 0, len(bindings))
	for _, binding := range bindings {
		if binding.Project != project {
			next = append(next, binding)
		}
	}
	if len(next) == len(bindings) {
		return nil
	}
	return s.write(next)
}

func (s Store) RenameProfile(oldName, newName string) error {
	bindings, err := s.List()
	if err != nil {
		return err
	}
	changed := false
	for i := range bindings {
		if bindings[i].Profile == oldName {
			bindings[i].Profile = newName
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return s.write(bindings)
}

func (s Store) RemoveProfile(name string) error {
	bindings, err := s.List()
	if err != nil {
		return err
	}
	next := make([]Binding, 0, len(bindings))
	for _, binding := range bindings {
		if binding.Profile != name {
			next = append(next, binding)
		}
	}
	if len(next) == len(bindings) {
		return nil
	}
	return s.write(next)
}

func (s Store) write(bindings []Binding) error {
	sort.Slice(bindings, func(i, j int) bool { return bindings[i].Project < bindings[j].Project })
	data, err := json.MarshalIndent(bindings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("bindings directory permissions are too broad; expected 0700")
	}
	file, err := os.CreateTemp(dir, ".bindings-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.Path)
}
