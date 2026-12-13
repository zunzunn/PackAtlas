package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwiftLiteralPackages(t *testing.T) {
	root := t.TempDir()
	source := `// .package(url: "https://invalid.test/Commented.git", from: "1")
let package = Package(
  name: "Example",
  dependencies: [
    .package(url: "https://github.com/Alamofire/Alamofire.git", from: "5.9.0"),
    .package(id: "apple/swift-collections", exact: "1.1.0"),
    .package(url: "https://example.org/SwiftNIO.git", .upToNextMajor(from: "2.0.0")),
    .package(path: "../local"),
    /* nested /* .package(url: "https://invalid.test/Nested.git", from: "1") */ comment */
  ]
)
`
	if err := os.WriteFile(filepath.Join(root, "Package.swift"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Ecosystem != "swift" || len(projects[0].Dependencies) != 3 {
		t.Fatalf("projects: %#v", projects)
	}
	want := map[string]string{"Alamofire": "5.9.0", "apple/swift-collections": "1.1.0", "SwiftNIO": "2.0.0"}
	for _, dep := range projects[0].Dependencies {
		if version, ok := want[dep.Name]; !ok || version != dep.Version {
			t.Fatalf("unexpected Swift dep: %#v", dep)
		}
	}
}

func TestSwiftDynamicPackageIsNotGuessed(t *testing.T) {
	deps, err := parseSwiftPackage([]byte(`.package(url: packageURL, from: version)`))
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 0 {
		t.Fatalf("unexpected dynamic dependency: %#v", deps)
	}
}
