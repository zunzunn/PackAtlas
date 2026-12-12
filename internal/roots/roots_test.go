package roots

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAddListRemove(t *testing.T) {
	tmp := t.TempDir()
	tmp, _ = filepath.EvalSymlinks(tmp)
	store := Store{Path: filepath.Join(tmp, "config", "roots.json")}
	a := filepath.Join(tmp, "a")
	b := filepath.Join(tmp, "b")
	for _, path := range []string{a, b} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Add(b); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(a); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(a); err != nil {
		t.Fatal(err)
	}
	got, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{a, b}) {
		t.Fatalf("roots: %v", got)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	got, err = store.List()
	if err != nil || len(got) != 2 {
		t.Fatalf("stale roots should remain removable: %v %v", got, err)
	}
	if err := store.Remove(a); err != nil {
		t.Fatal(err)
	}
	got, err = store.List()
	if err != nil || !reflect.DeepEqual(got, []string{b}) {
		t.Fatalf("roots after removal: %v %v", got, err)
	}
}

func TestRejectsFilesAndMissingRoots(t *testing.T) {
	tmp := t.TempDir()
	tmp, _ = filepath.EvalSymlinks(tmp)
	store := Store{Path: filepath.Join(tmp, "roots.json")}
	file := filepath.Join(tmp, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(file); err == nil {
		t.Fatal("expected file rejection")
	}
	if err := store.Add(filepath.Join(tmp, "missing")); err == nil {
		t.Fatal("expected missing path rejection")
	}
	if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
		t.Fatalf("registry should not have been created: %v", err)
	}
}

func TestCanonicalizesSymlinks(t *testing.T) {
	tmp := t.TempDir()
	tmp, _ = filepath.EvalSymlinks(tmp)
	store := Store{Path: filepath.Join(tmp, "roots.json")}
	real := filepath.Join(tmp, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(tmp, "alias")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := store.Add(link); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(real); err != nil {
		t.Fatal(err)
	}
	got, err := store.List()
	if err != nil || !reflect.DeepEqual(got, []string{real}) {
		t.Fatalf("canonical roots: %v %v", got, err)
	}
	if err := store.Remove(link); err != nil {
		t.Fatal(err)
	}
	got, err = store.List()
	if err != nil || len(got) != 0 {
		t.Fatalf("remove alias: %v %v", got, err)
	}
}
