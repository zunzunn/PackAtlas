package bindings

import (
	"os"
	"path/filepath"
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
