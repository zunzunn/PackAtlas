package scan

import (
	"reflect"
	"testing"
)

func TestParsePubspecTopLevelDependencies(t *testing.T) {
	deps, err := parsePubspec([]byte(`name: demo
environment:
  sdk: ^3.5.0
dependencies:
  http: ^1.2.0
  local_package:
    path: ../local
dev_dependencies:
  test: "^1.25.0" # test runner
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Dependency{
		{Name: "http", Version: "^1.2.0", Direct: true, Group: "dependencies"},
		{Name: "local_package", Direct: true, Group: "dependencies"},
		{Name: "test", Version: "^1.25.0", Direct: true, Group: "dev_dependencies"},
	}
	if !reflect.DeepEqual(deps, want) {
		t.Fatalf("deps=%#v", deps)
	}
}
