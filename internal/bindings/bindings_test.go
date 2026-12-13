package bindings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBindingLifecycle(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "app")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatal(err)
	}
	s := Store{Path: filepath.Join(root, "config", "bindings.json")}
	if err := s.Set(project, "dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set(project, "staging"); err != nil {
		t.Fatal(err)
	}
	if err := s.RenameProfile("staging", "preview"); err != nil {
		t.Fatal(err)
	}
	profile, ok, err := s.Get(project)
	if err != nil || !ok || profile != "preview" {
		t.Fatalf("get=%q,%v,%v", profile, ok, err)
	}
	list, err := s.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%#v err=%v", list, err)
	}
	if err := s.RemoveProfile("preview"); err != nil {
		t.Fatal(err)
	}
	_, ok, err = s.Get(project)
	if err != nil || ok {
		t.Fatalf("still bound: %v,%v", ok, err)
	}
}

func TestRefusesUnsafeOrCorruptBindingStorage(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "app")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "config")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "bindings.json")
	s := Store{Path: path}
	for _, data := range []string{"null", "{}", `[{"project":"relative","profile":"dev"}]`, `[{"project":"` + project + `","profile":"dev"},{"project":"` + project + `","profile":"prod"}]`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.List(); err == nil {
			t.Fatalf("accepted corrupt data: %s", data)
		}
		if err := s.Set(project, "new"); err == nil {
			t.Fatal("overwrote corrupt storage")
		}
		stored, err := os.ReadFile(path)
		if err != nil || string(stored) != data {
			t.Fatalf("corrupt storage was changed: %q, %v", stored, err)
		}
	}
	if err := os.WriteFile(path, []byte("[]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil || !strings.Contains(err.Error(), "permissions") {
		t.Fatalf("wide file permissions accepted: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "target"), path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("symlink bindings path accepted")
	}
}

func TestStaleBindingsAreReportedWithoutDeletion(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "app")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatal(err)
	}
	s := Store{Path: filepath.Join(root, "config", "bindings.json")}
	if err := s.Set(project, "dev"); err != nil {
		t.Fatal(err)
	}
	canonicalProject, err := filepath.EvalSymlinks(project)
	if err != nil {
		t.Fatal(err)
	}
	stale, err := s.Stale()
	if err != nil || len(stale) != 0 {
		t.Fatalf("initial stale=%v err=%v", stale, err)
	}
	if err := os.Remove(project); err != nil {
		t.Fatal(err)
	}
	stale, err = s.Stale()
	if err != nil || len(stale) != 1 || stale[0].Project != canonicalProject {
		t.Fatalf("stale=%v err=%v", stale, err)
	}
	all, err := s.List()
	if err != nil || len(all) != 1 {
		t.Fatalf("binding was deleted: %v, %v", all, err)
	}
	if err := s.Remove(project); err != nil {
		t.Fatal(err)
	}
	stale, err = s.Stale()
	if err != nil || len(stale) != 0 {
		t.Fatalf("stale after removal=%v err=%v", stale, err)
	}
}
