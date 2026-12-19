package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// DiskStore is an on-disk filestore implementation that is particularly useful
// for development
type DiskStore struct {
	rootDir string
}

// DefaultDirPerms is the Default directory permissions expected by DiskStore
const DefaultDirPerms = 0755

// DefaultFilePerms is the Default file permissions expected by DiskStore
const DefaultFilePerms = 0644

// ErrInvalidName is returned for a file name that is empty or would fall
// outside the directory for its data type.
var ErrInvalidName = errors.New("invalid file name")

// NewDiskStore returns a new Filestore that is on-disk. The root directory
// must already exist; a subdirectory is created in it for each data type.
func NewDiskStore(root string) (*DiskStore, error) {
	ds := &DiskStore{
		rootDir: root,
	}
	err := ds.makeGenDirs()
	if err != nil {
		return nil, err
	}
	return ds, nil
}

// makeGenDirs ensures that paths exist for each of the expected file outputs
func (ds *DiskStore) makeGenDirs() error {
	fileInfo, err := os.Stat(ds.rootDir)
	if err != nil {
		return err
	}
	if !fileInfo.IsDir() {
		return fmt.Errorf("root %v is not a directory", ds.rootDir)
	}
	for _, t := range storedDataTypes {
		curDir := filepath.Join(ds.rootDir, string(t))
		fileInfo, err := os.Stat(curDir)
		switch {
		case errors.Is(err, os.ErrNotExist):
			if err := os.Mkdir(curDir, DefaultDirPerms); err != nil {
				return err
			}
		case err != nil:
			return err
		case !fileInfo.IsDir():
			return fmt.Errorf("non-directory is in place of directory %v", curDir)
		}
	}
	return nil
}

// Get is a method to retrieve string content from a file on Filestore
func (ds *DiskStore) Get(ctx context.Context, t StoredDataType, filename string) (string, error) {
	p, err := ds.path(t, filename)
	if err != nil {
		return "", err
	}
	bytes, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// List is method to list the files stored for a data type, in name order.
func (ds *DiskStore) List(ctx context.Context, t StoredDataType) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(ds.rootDir, string(t)))
	if err != nil {
		return nil, err
	}

	ret := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			ret = append(ret, e.Name())
		}
	}
	return ret, nil
}

// Put is method to Put a file to disk
func (ds *DiskStore) Put(ctx context.Context, t StoredDataType, filename string, contents string) error {
	p, err := ds.path(t, filename)
	if err != nil {
		return err
	}
	return os.WriteFile(p, []byte(contents), DefaultFilePerms)
}

// path returns where a file of the given type is stored. The name must be a
// plain file name, so that nothing can be read or written outside the
// directory for its type.
func (ds *DiskStore) path(t StoredDataType, filename string) (string, error) {
	if filename == "" || filename == "." || filename == ".." || filepath.Base(filename) != filename {
		return "", fmt.Errorf("%w: %q", ErrInvalidName, filename)
	}
	return filepath.Join(ds.rootDir, string(t), filename), nil
}

var _ Filestore = &DiskStore{}
