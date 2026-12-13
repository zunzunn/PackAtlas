package envs

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProfileLifecycle(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "profiles"))
	if err := s.Create("my-app.dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("my-app.dev", "DATABASE_URL", "postgres://local"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("my-app.dev", "EMPTY", ""); err != nil {
		t.Fatal(err)
	}
	names, err := s.ListProfiles()
	if err != nil || !reflect.DeepEqual(names, []string{"my-app.dev"}) {
		t.Fatalf("names=%v err=%v", names, err)
	}
	keys, err := s.Keys("my-app.dev")
	if err != nil || !reflect.DeepEqual(keys, []string{"DATABASE_URL", "EMPTY"}) {
		t.Fatalf("keys=%v err=%v", keys, err)
	}
	value, ok, err := s.Get("my-app.dev", "DATABASE_URL")
	if err != nil || !ok || value != "postgres://local" {
		t.Fatalf("get=%q,%v,%v", value, ok, err)
	}
	if err := s.Unset("my-app.dev", "EMPTY"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("my-app.dev"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Keys("my-app.dev"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestPermissionsAndValidation(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "profiles"))
	if err := s.Create("../escape"); err == nil {
		t.Fatal("accepted unsafe profile name")
	}
	if err := s.Create("safe"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("safe", "BAD-KEY", "x"); err == nil {
		t.Fatal("accepted unsafe key")
	}
	path := filepath.Join(s.Dir, "safe.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
	dir, err := os.Stat(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if dir.Mode().Perm() != 0700 {
		t.Fatalf("directory mode=%o", dir.Mode().Perm())
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Keys("safe"); err == nil {
		t.Fatal("read overexposed profile")
	}
}

func TestCreateNeverReplacesExistingProfile(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "profiles"))
	if err := s.Create("dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "TOKEN", "keep-me"); err != nil {
		t.Fatal(err)
	}
	if err := s.Create("dev"); err == nil {
		t.Fatal("duplicate create succeeded")
	}
	value, ok, err := s.Get("dev", "TOKEN")
	if err != nil || !ok || value != "keep-me" {
		t.Fatalf("existing data changed: value=%q ok=%v err=%v", value, ok, err)
	}
	if matches, err := filepath.Glob(filepath.Join(s.Dir, ".packatlas-*")); err != nil || len(matches) != 0 {
		t.Fatalf("temporary files remain: %v, %v", matches, err)
	}
}

func TestRenderMissingAndExport(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles"))
	if err := s.Create("dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "A", "hello world"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "B", "line1\nline2"); err != nil {
		t.Fatal(err)
	}
	content, err := s.Render("dev")
	if err != nil {
		t.Fatal(err)
	}
	if content != "A=\"hello world\"\nB=\"line1\\nline2\"\n" {
		t.Fatalf("render=%q", content)
	}
	example := filepath.Join(dir, ".env.example")
	if err := os.WriteFile(example, []byte("# demo\nA=\nexport C=placeholder\nC=again\nINVALID LINE\n"), 0600); err != nil {
		t.Fatal(err)
	}
	missing, err := s.Missing("dev", example)
	if err != nil || !reflect.DeepEqual(missing, []string{"C"}) {
		t.Fatalf("missing=%v err=%v", missing, err)
	}
	target := filepath.Join(dir, ".env")
	if err := s.WriteDotenv("dev", target, false); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteDotenv("dev", target, false); err == nil {
		t.Fatal("overwrote without permission")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("export mode=%o", info.Mode().Perm())
	}
	data, err := os.ReadFile(target)
	if err != nil || strings.TrimSpace(string(data)) != strings.TrimSpace(content) {
		t.Fatalf("export=%q err=%v", data, err)
	}
}

func TestImportDotenv(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles"))
	if err := s.Create("dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "EXISTING", "old"); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "input.env")
	if err := os.WriteFile(input, []byte("# comment\nexport EXISTING=new\nNEW=\"two words\"\nSINGLE='literal value'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	count, err := s.ImportDotenv("dev", input, false)
	if err != nil || count != 2 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	value, _, err := s.Get("dev", "EXISTING")
	if err != nil || value != "old" {
		t.Fatalf("existing=%q err=%v", value, err)
	}
	count, err = s.ImportDotenv("dev", input, true)
	if err != nil || count != 3 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	value, _, err = s.Get("dev", "EXISTING")
	if err != nil || value != "new" {
		t.Fatalf("existing=%q err=%v", value, err)
	}
	if err := os.WriteFile(input, []byte("MALFORMED"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportDotenv("dev", input, true); err == nil {
		t.Fatal("accepted malformed assignment")
	}
}

func TestCloneDoesNotOverwrite(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "profiles"))
	if err := s.Create("base"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("base", "TOKEN", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := s.Clone("base", "copy"); err != nil {
		t.Fatal(err)
	}
	if err := s.Clone("base", "copy"); err == nil {
		t.Fatal("overwrote clone")
	}
	value, ok, err := s.Get("copy", "TOKEN")
	if err != nil || !ok || value != "secret" {
		t.Fatalf("clone value=%q ok=%v err=%v", value, ok, err)
	}
	if err := s.Set("base", "TOKEN", "changed"); err != nil {
		t.Fatal(err)
	}
	value, _, err = s.Get("copy", "TOKEN")
	if err != nil || value != "secret" {
		t.Fatalf("clone changed unexpectedly: %q, %v", value, err)
	}
}

func TestRenamePreservesValuesAndRefusesOverwrite(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "profiles"))
	if err := s.Create("before"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("before", "TOKEN", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := s.Create("taken"); err != nil {
		t.Fatal(err)
	}
	if err := s.Rename("before", "taken"); err == nil {
		t.Fatal("overwrote existing profile")
	}
	if _, ok, err := s.Get("before", "TOKEN"); err != nil || !ok {
		t.Fatalf("source lost after collision: %v", err)
	}
	if err := s.Rename("before", "../unsafe"); err == nil {
		t.Fatal("accepted invalid destination")
	}
	if err := s.Rename("before", "after"); err != nil {
		t.Fatal(err)
	}
	value, ok, err := s.Get("after", "TOKEN")
	if err != nil || !ok || value != "secret" {
		t.Fatalf("renamed value=%q ok=%v err=%v", value, ok, err)
	}
	if _, err := s.Keys("before"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old name still exists: %v", err)
	}
	if err := s.Rename("after", "after"); err == nil {
		t.Fatal("accepted same name")
	}
}

func TestExtraKeysAgainstExample(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles"))
	if err := s.Create("dev"); err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{"SHARED": "x", "Z_EXTRA": "secret", "A_EXTRA": ""} {
		if err := s.Set("dev", key, value); err != nil {
			t.Fatal(err)
		}
	}
	example := filepath.Join(dir, ".env.example")
	if err := os.WriteFile(example, []byte("# comment\nSHARED=\nexport REQUIRED=\nREQUIRED=again\nINVALID-KEY=no\n"), 0600); err != nil {
		t.Fatal(err)
	}
	extra, err := s.Extra("dev", example)
	if err != nil || !reflect.DeepEqual(extra, []string{"A_EXTRA", "Z_EXTRA"}) {
		t.Fatalf("extra=%v err=%v", extra, err)
	}
	missing, err := s.Missing("dev", example)
	if err != nil || !reflect.DeepEqual(missing, []string{"REQUIRED"}) {
		t.Fatalf("missing=%v err=%v", missing, err)
	}
	if _, err := s.Extra("dev", filepath.Join(dir, "absent")); err == nil {
		t.Fatal("missing example silently accepted")
	}
}

func TestRejectsNULValuesWithoutChangingProfile(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles"))
	if err := s.Create("dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "KEEP", "original"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "BAD", "left\x00right"); err == nil {
		t.Fatal("accepted NUL in Set")
	}
	input := filepath.Join(dir, "input.env")
	if err := os.WriteFile(input, []byte("NEW=good\nBAD=left\x00right\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportDotenv("dev", input, false); err == nil {
		t.Fatal("accepted NUL in import")
	}
	keys, err := s.Keys("dev")
	if err != nil || !reflect.DeepEqual(keys, []string{"KEEP"}) {
		t.Fatalf("profile changed: keys=%v err=%v", keys, err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "dev.json"), []byte(`{"BAD":"left\u0000right"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Keys("dev"); err == nil {
		t.Fatal("read profile with NUL value")
	}
}

func TestRejectsInvalidUTF8WithoutChangingProfile(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "profiles"))
	if err := s.Create("dev"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("dev", "KEEP", "original"); err != nil {
		t.Fatal(err)
	}
	invalid := string([]byte{'a', 0xff, 'b'})
	if err := s.Set("dev", "BAD", invalid); err == nil {
		t.Fatal("accepted invalid UTF-8 in Set")
	}
	input := filepath.Join(dir, "input.env")
	if err := os.WriteFile(input, []byte("NEW="+invalid+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportDotenv("dev", input, false); err == nil {
		t.Fatal("accepted invalid UTF-8 in import")
	}
	value, ok, err := s.Get("dev", "KEEP")
	if err != nil || !ok || value != "original" {
		t.Fatalf("existing value changed: %q, %v, %v", value, ok, err)
	}
	keys, err := s.Keys("dev")
	if err != nil || !reflect.DeepEqual(keys, []string{"KEEP"}) {
		t.Fatalf("profile keys changed: %v, %v", keys, err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "dev.json"), append([]byte(`{"BAD":"`), append([]byte(invalid), []byte(`"}`)...)...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Keys("dev"); err == nil {
		t.Fatal("read profile with invalid UTF-8")
	}
}
