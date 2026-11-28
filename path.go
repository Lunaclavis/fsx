package fsx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var ErrSymlinkNotAllowed error = errors.New(msgSymlinkNotAllowed)

func wrapErr(op, path string, err error) error {
	return &os.PathError{Op: op, Path: path, Err: err}
}

// OpenFile opens the file at the given path. If followLast is true, it calls
// [os.OpenFile] directly with flag and perm unchanged. Otherwise, it refuses
// to follow a symbolic link or reparse point in the final path component.
func OpenFile(path string, flag int, perm os.FileMode, followLast bool) (*os.File, error) {
	if followLast {
		return os.OpenFile(path, flag, perm)
	}
	return openFile(path, flag, perm)
}

// OpenFileInRoot opens the file at the given path within the given [os.Root].
// If followLast is true, it calls [os.Root.OpenFile] directly with flag and
// perm unchanged. Otherwise, it refuses to follow a symbolic link or reparse
// point in the final path component.
func OpenFileInRoot(root *os.Root, path string, flag int, perm os.FileMode, followLast bool) (*os.File, error) {
	if followLast {
		return root.OpenFile(path, flag, perm)
	}
	return openFileInRoot(root, path, flag, perm)
}

// Symlink wraps [os.Symlink]. If newname already exists and is not a
// directory, Symlink replaces it atomically. The parent directory of
// newname must exist.
func Symlink(oldname, newname string) (err error) {
	// Fast path
	err = os.Symlink(oldname, newname)
	if err == nil || !errors.Is(err, os.ErrExist) {
		return
	}

	base := filepath.Base(newname)
	if !strings.HasPrefix(base, ".") {
		base = "." + base
	}

	d, err := os.MkdirTemp(filepath.Dir(newname), base)
	if err != nil {
		return
	}

	cleanup := true
	defer func() {
		if cleanup {
			if removeErr := os.RemoveAll(d); removeErr != nil {
				err = errors.Join(err, fmt.Errorf("%w: %w", ErrRemoveTempDir, removeErr))
			}
		}
	}()

	symlink := filepath.Join(d, "tmp.symlink")
	if err = os.Symlink(oldname, symlink); err != nil {
		return
	}

	if err = os.Rename(symlink, newname); err != nil {
		return
	}

	cleanup = false
	if err = os.Remove(d); err != nil {
		return fmt.Errorf("%w: %w", ErrRemoveTempDir, err)
	}

	return nil
}

// SymlinkInRoot wraps [os.Root.Symlink]. If newname already exists and is
// not a directory, SymlinkInRoot replaces it atomically. The newname must
// be a relative path within root, and its parent directory must exist.
func SymlinkInRoot(root *os.Root, oldname, newname string) (err error) {
	// Fast path
	err = root.Symlink(oldname, newname)
	if err == nil || !errors.Is(err, os.ErrExist) {
		return
	}

	base := filepath.Base(newname)
	if !strings.HasPrefix(base, ".") {
		base = "." + base
	}

	d, err := MkdirTempInRoot(root, filepath.Join(filepath.Dir(newname), base))
	if err != nil {
		return
	}

	cleanup := true
	defer func() {
		if cleanup {
			if removeErr := root.RemoveAll(d); removeErr != nil {
				err = errors.Join(err, fmt.Errorf("%w: %w", ErrRemoveTempDir, removeErr))
			}
		}
	}()

	symlink := filepath.Join(d, "tmp.symlink")
	if err = root.Symlink(oldname, symlink); err != nil {
		return
	}

	if err = root.Rename(symlink, newname); err != nil {
		return
	}

	cleanup = false
	if err = root.Remove(d); err != nil {
		return fmt.Errorf("%w: %w", ErrRemoveTempDir, err)
	}

	return nil
}
