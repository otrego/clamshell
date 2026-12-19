package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/otrego/clamshell/go/movetree"
)

func TestFilterSGFs(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.sgf", "a.SGF", "notes.txt", "sgf"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("(;GM[1])"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	// A directory whose name ends in .sgf is not a game record.
	if err := os.Mkdir(filepath.Join(dir, "folder.sgf"), 0755); err != nil {
		t.Fatal(err)
	}
	single := filepath.Join(t.TempDir(), "single.sgf")
	if err := os.WriteFile(single, []byte("(;GM[1])"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := filterSGFs([]string{dir, single, filepath.Join(dir, "notes.txt")})
	if err != nil {
		t.Fatal(err)
	}
	exp := []string{filepath.Join(dir, "a.SGF"), filepath.Join(dir, "b.sgf"), single}
	if !reflect.DeepEqual(got, exp) {
		t.Errorf("got %v, expected %v", got, exp)
	}

	if _, err := filterSGFs([]string{filepath.Join(dir, "missing.sgf")}); err == nil {
		t.Error("missing file: expected an error")
	}
}

func TestProblemName(t *testing.T) {
	p := &problem{originalFile: "2019-04-30-1.sgf", path: movetree.Path{0, 0, 0, 1}}
	if got, exp := p.name(), "2019-04-30-1-0x3-1.sgf"; got != exp {
		t.Errorf("got %q, expected %q", got, exp)
	}
}

func TestResolveOutputDir(t *testing.T) {
	base := t.TempDir()

	// An absolute path is used as given, and created with its parents.
	abs := filepath.Join(base, "deep", "out")
	got, err := resolveOutputDir(abs)
	if err != nil {
		t.Fatal(err)
	}
	if got != abs {
		t.Errorf("got %q, expected %q", got, abs)
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		t.Errorf("output dir was not created: %v", err)
	}

	// A relative path is taken from the current directory.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })
	got, err = resolveOutputDir("rel")
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(base, "rel")); err != nil || !fi.IsDir() {
		t.Errorf("relative output dir %q was not created under the current directory: %v", got, err)
	}

	// A file in the way is an error.
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveOutputDir(filepath.Join(file, "out")); err == nil {
		t.Error("output dir under a file: expected an error")
	}
}
