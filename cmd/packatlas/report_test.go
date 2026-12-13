package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportEscapesManifestContentAndRefusesOverwrite(t *testing.T) {
	root := t.TempDir()
	manifest := `{"dependencies":{"<script>alert(1)</script>":"1"}}`
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "report.html")
	if code := reportCommand([]string{root, "--out", output}); code != 0 {
		t.Fatalf("report exit=%d", code)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "<script>alert(1)</script>") || !strings.Contains(string(data), "&lt;script&gt;") {
		t.Fatal("manifest content was not escaped")
	}
	if code := reportCommand([]string{root, "--out", output}); code == 0 {
		t.Fatal("overwrote report")
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
}
