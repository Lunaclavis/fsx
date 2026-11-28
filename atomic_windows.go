//go:build windows

package fsx

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func rename(oldpath, newpath string) error {
	if strings.EqualFold(oldpath, newpath) {
		return os.Rename(oldpath, newpath)
	}
	src, dst := fixLongPath(oldpath), fixLongPath(newpath)
	if strings.EqualFold(src, dst) {
		return os.Rename(oldpath, newpath)
	}
	// Attempts to preserve the original file's attributes and ACLs.
	err := replaceFile(src, dst)
	if err == nil {
		return nil
	}
	if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	// Falls back to a regular rename.
	return os.Rename(oldpath, newpath)
}

func replaceFile(srcFile, dstFile string) error {
	src, err := windows.UTF16PtrFromString(srcFile)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(dstFile)
	if err != nil {
		return err
	}
	return replaceFileW(dst, src, nil, 0, nil, nil)
}
