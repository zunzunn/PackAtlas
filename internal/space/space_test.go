package space

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zunzunn/PackAtlas/internal/scan"
)

func TestScanCountsLocalFilesOnceAndSkipsLinks(t *testing.T) {
	root := t.TempDir()
	modules := filepath.Join(root, "app", "node_modules")
	if err := os.MkdirAll(modules, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modules, "package.txt"), []byte("12345"), 0600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(modules, "linked")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	projects := []scan.Project{{Path: "app", Ecosystem: "npm"}, {Path: "app", Ecosystem: "npm"}}
	entries, err := Scan(projects, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Bytes != 5 || entries[0].Files != 1 {
		t.Fatalf("entries=%#v", entries)
	}
}
