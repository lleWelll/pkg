package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFindModulesMatchesPackageNameAndDeduplicatesVersions(t *testing.T) {
	root := t.TempDir()
	makeDir(t, root, "github.com", "k0kubun", "pp@v1.0.0")
	makeDir(t, root, "github.com", "k0kubun", "pp@v2.0.0")
	makeDir(t, root, "github.com", "!puerkito!bio", "pp@v1.2.3")
	makeDir(t, root, "github.com", "example", "application@v0.1.0")
	makeDir(t, root, "github.com", "example", "not-a-match@v1.0.0")

	got, err := findModules(root, "pp")
	if err != nil {
		t.Fatalf("findModules returned error: %v", err)
	}

	want := []string{
		"github.com/PuerkitoBio/pp",
		"github.com/example/application",
		"github.com/k0kubun/pp",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findModules() = %#v, want %#v", got, want)
	}
}

func TestFindModulesMatchesCaseInsensitively(t *testing.T) {
	root := t.TempDir()
	makeDir(t, root, "github.com", "example", "!my!pkg@v1.0.0")

	got, err := findModules(root, "mypkg")
	if err != nil {
		t.Fatalf("findModules returned error: %v", err)
	}

	want := []string{"github.com/example/MyPkg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findModules() = %#v, want %#v", got, want)
	}
}

func TestFindModulesReturnsNoMatchesForMissingRoot(t *testing.T) {
	got, err := findModules(filepath.Join(t.TempDir(), "missing"), "pp")
	if err != nil {
		t.Fatalf("findModules returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("findModules() = %#v, want no matches", got)
	}
}

func makeDir(t *testing.T, parts ...string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(parts...), 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
}
