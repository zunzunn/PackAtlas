package scan

import "testing"

func TestParseVcpkgDependencies(t *testing.T) {
	deps, err := parseVcpkg([]byte(`{"dependencies":["fmt",{"name":"openssl","version>=":"3.0"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 2 || deps[0].Name != "fmt" || deps[1].Name != "openssl" || deps[1].Version != "3.0" {
		t.Fatalf("deps=%#v", deps)
	}
}

func TestParseConanRequires(t *testing.T) {
	deps, err := parseConan([]byte(`[requires]
fmt/10.2.1
[tool_requires]
cmake/3.27.0
[generators]
CMakeDeps
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 2 || deps[0].Name != "fmt" || deps[0].Version != "10.2.1" || deps[1].Name != "cmake" || deps[1].Group != "tool_requires" {
		t.Fatalf("deps=%#v", deps)
	}
}
