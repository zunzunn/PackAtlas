package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCleanRequiresExplicitYesAndPreservesManifest(t *testing.T) {
	project := t.TempDir()
	manifest := filepath.Join(project, "package.json")
	modules := filepath.Join(project, "node_modules")
	if err := os.WriteFile(manifest, []byte(`{"dependencies":{"a":"1"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(modules, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modules, "a.txt"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := cleanCommand([]string{project, "node_modules"}); code != 0 {
		t.Fatalf("preview exit=%d", code)
	}
	if _, err := os.Stat(modules); err != nil {
		t.Fatal("preview removed directory")
	}
	if code := cleanCommand([]string{project, "node_modules", "--yes"}); code != 0 {
		t.Fatalf("clean exit=%d", code)
	}
	if _, err := os.Stat(modules); !os.IsNotExist(err) {
		t.Fatalf("directory still exists: %v", err)
	}
	if _, err := os.Stat(manifest); err != nil {
		t.Fatal("manifest was removed")
	}
}

func TestCleanRejectsSymlinkedDirectory(t *testing.T) {
	project := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, "node_modules")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if code := cleanCommand([]string{project, "node_modules", "--yes"}); code == 0 {
		t.Fatal("accepted symlinked dependency directory")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("outside directory was removed")
	}
}
