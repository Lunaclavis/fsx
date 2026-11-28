//go:build unix

package fsx

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

const msgSymlinkNotAllowed string = "refusing to follow symbolic link in final component"

func openFile(path string, flag int, perm os.FileMode) (*os.File, error) {
	f, err := os.OpenFile(path, flag|syscall.O_NOFOLLOW, perm)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.EMLINK) {
			if p, ok := err.(*os.PathError); ok {
				p.Err = fmt.Errorf("%w: %w", ErrSymlinkNotAllowed, p.Err)
			} else {
				err = fmt.Errorf("%w: %w", ErrSymlinkNotAllowed, err)
			}
		}
		return nil, err
	}
	return f, nil
}

func openFileInRoot(root *os.Root, path string, flag int, perm os.FileMode) (*os.File, error) {
	f, err := root.OpenFile(path, flag|syscall.O_NOFOLLOW, perm)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.EMLINK) {
			if p, ok := err.(*os.PathError); ok {
				p.Err = fmt.Errorf("%w: %w", ErrSymlinkNotAllowed, p.Err)
			} else {
				err = fmt.Errorf("%w: %w", ErrSymlinkNotAllowed, err)
			}
		}
		return nil, err
	}
	return f, nil
}
