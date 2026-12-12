package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCSProjPackageReferences(t *testing.T) {
	root := t.TempDir()
	data := `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><PackageReference Include="Newtonsoft.Json" Version="13.0.3"/><PackageReference Include="xunit"><Version>2.9.2</Version></PackageReference><ProjectReference Include="../lib/lib.csproj"/></ItemGroup></Project>`
	if err := os.WriteFile(filepath.Join(root, "App.csproj"), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Ecosystem != "nuget" || len(projects[0].Dependencies) != 2 {
		t.Fatalf("projects: %#v", projects)
	}
	if projects[0].Dependencies[0].Name != "Newtonsoft.Json" || projects[0].Dependencies[0].Version != "13.0.3" {
		t.Fatalf("first dep: %#v", projects[0].Dependencies[0])
	}
	if projects[0].Dependencies[1].Name != "xunit" || projects[0].Dependencies[1].Version != "2.9.2" {
		t.Fatalf("second dep: %#v", projects[0].Dependencies[1])
	}
}
