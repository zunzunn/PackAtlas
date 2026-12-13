package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanRejectsOversizedManifest(t *testing.T) {
	root := t.TempDir()
	data := append([]byte(`{"dependencies":{}`), []byte(strings.Repeat(" ", maxManifestBytes))...)
	if err := os.WriteFile(filepath.Join(root, "package.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), "package.json") || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected manifest size error, got %v", err)
	}
}

func TestScanRejectsOversizedRequirementsInclude(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "requirements.txt"), []byte("-r extra.txt\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "extra.txt"), []byte(strings.Repeat("x", maxManifestBytes+1)), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), "extra.txt") || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected include size error, got %v", err)
	}
}
