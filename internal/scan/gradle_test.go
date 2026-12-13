package scan

import (
	"reflect"
	"testing"
)

func TestParseGradleLiteralCoordinates(t *testing.T) {
	deps, err := parseGradle([]byte(`dependencies {
    implementation("org.example:core:1.2.0")
    testImplementation 'org.junit.jupiter:junit-jupiter:5.11.0'
    api(libs.kotlin.stdlib)
    implementation(project(":shared"))
}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Dependency{
		{Name: "org.example:core", Version: "1.2.0", Direct: true, Group: "implementation"},
		{Name: "org.junit.jupiter:junit-jupiter", Version: "5.11.0", Direct: true, Group: "testImplementation"},
	}
	if !reflect.DeepEqual(deps, want) {
		t.Fatalf("deps=%#v", deps)
	}
}
