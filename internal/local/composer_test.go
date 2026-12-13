package local

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/zunzunn/PackAtlas/internal/scan"
)

func TestComposerInstalledMetadata(t *testing.T) {
	for _, fixture := range []string{
		`[{"name":"monolog/monolog","version":"3.8.0"}]`,
		`{"packages":[{"name":"monolog/monolog","version":"3.8.0"}]}`,
	} {
		root := t.TempDir()
		metadata := filepath.Join(root, "vendor", "composer", "installed.json")
		if err := os.MkdirAll(filepath.Dir(metadata), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(metadata, []byte(fixture), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := List([]scan.Project{{Path: ".", Ecosystem: "php"}}, root)
		if err != nil {
			t.Fatal(err)
		}
		want := []Package{{Project: ".", Ecosystem: "php", Name: "monolog/monolog", Version: "3.8.0"}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got=%#v", got)
		}
	}
}
