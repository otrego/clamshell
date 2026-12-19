package storage

import (
	"context"
	"errors"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestDiskGetNoFileErrors(t *testing.T) {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "prefix")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	ds, err := NewDiskStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ds.Get(ctx, Games, "testfile.json")
	if err == nil {
		t.Fatal(err)
	}
}

func TestDiskStorePutAndGet(t *testing.T) {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "prefix")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	ds, err := NewDiskStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	contents := "{\"some\": \"value\"}"
	if err := ds.Put(ctx, Games, "testfile.json", contents); err != nil {
		t.Fatal(err)
	}

	result, err := ds.Get(ctx, Games, "testfile.json")
	if err != nil {
		t.Fatal(err)
	}
	if result != contents {
		t.Errorf("Stored and retrieve result not equal to expected '%v' '%v'", result, contents)
	}
}

func TestEnsurePathExistsCreatesDir(t *testing.T) {
	tmp := os.TempDir()
	root := path.Join(tmp, "otrego_data_test"+strconv.Itoa(rand.Int()))
	defer os.RemoveAll(root)

	err := os.Mkdir(root, DefaultDirPerms)
	if err != nil {
		t.Fatal(err, " Could not make a directory in temp dir")
	}
	_, err = NewDiskStore(root)

	if err != nil {
		t.Fatal(err, "Could not make the expected directories for otrego")
	}
	var files []string
	if err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		files = append(files, path)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	for _, dirName := range storedDataTypes {
		found := false
		for _, file := range files {
			if strings.Contains(file, string(dirName)) {
				found = true
			}
		}
		if !found {
			t.Fatalf("could not find %s", dirName)
		}
	}
}

func TestEnsurePathExistsErrors(t *testing.T) {
	tmp := os.TempDir()
	root := path.Join(tmp, "nonexistent_"+strconv.Itoa(rand.Int()))

	d := &DiskStore{rootDir: root}

	if err := d.makeGenDirs(); err == nil {
		t.Fatal("got nil error, there should be an error when if dir doesn't exist")
	}
}

func newTestStore(t *testing.T) *DiskStore {
	t.Helper()
	ds, err := NewDiskStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

// List returns the files of the requested type, not the type directories.
func TestDiskStoreList(t *testing.T) {
	ctx := context.Background()
	ds := newTestStore(t)

	got, err := ds.List(ctx, Problems)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty store: got %v, err %v", got, err)
	}

	for _, f := range []struct {
		t    StoredDataType
		name string
	}{
		{Problems, "b.sgf"},
		{Problems, "a.sgf"},
		{Games, "game.sgf"},
	} {
		if err := ds.Put(ctx, f.t, f.name, "(;GM[1])"); err != nil {
			t.Fatal(err)
		}
	}

	got, err = ds.List(ctx, Problems)
	if err != nil {
		t.Fatal(err)
	}
	if exp := []string{"a.sgf", "b.sgf"}; !reflect.DeepEqual(got, exp) {
		t.Errorf("Problems: got %v, expected %v", got, exp)
	}
	got, err = ds.List(ctx, Games)
	if err != nil {
		t.Fatal(err)
	}
	if exp := []string{"game.sgf"}; !reflect.DeepEqual(got, exp) {
		t.Errorf("Games: got %v, expected %v", got, exp)
	}
}

// A name may not reach outside the directory for its type.
func TestDiskStoreRejectsPaths(t *testing.T) {
	ctx := context.Background()
	ds := newTestStore(t)
	for _, name := range []string{"", ".", "..", "../escape.sgf", "sub/file.sgf", "/etc/passwd"} {
		if err := ds.Put(ctx, Games, name, "x"); !errors.Is(err, ErrInvalidName) {
			t.Errorf("Put(%q): got err %v, expected ErrInvalidName", name, err)
		}
		if _, err := ds.Get(ctx, Games, name); !errors.Is(err, ErrInvalidName) {
			t.Errorf("Get(%q): got err %v, expected ErrInvalidName", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(ds.rootDir, "escape.sgf")); err == nil {
		t.Error("a file was written outside its type directory")
	}
}

func TestNewDiskStoreErrors(t *testing.T) {
	dir := t.TempDir()

	// The root is a file.
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, DefaultFilePerms); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDiskStore(file); err == nil {
		t.Error("root is a file: expected an error")
	}

	// A file sits where a type directory should be.
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, DefaultDirPerms); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, string(Games)), nil, DefaultFilePerms); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDiskStore(root); err == nil {
		t.Error("file in place of a type directory: expected an error")
	}

	// Opening an existing store again is fine.
	ds := newTestStore(t)
	if _, err := NewDiskStore(ds.rootDir); err != nil {
		t.Errorf("reopening a store: %v", err)
	}
}
