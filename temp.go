package fsx

import (
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
)

const (
	// Infix for temporary filenames.
	patternInfix string = ".tmp"

	// Default permissions for newly created temporary files.
	defaultPerm os.FileMode = 0o600
)

var (
	ErrRemoveTempFile error = errors.New("temporary file removal failed")
	ErrRemoveTempDir  error = errors.New("temporary directory removal failed")
)

// nextRandom returns a random decimal string.
func nextRandom() string {
	return strconv.FormatInt(int64(rand.Int32()), 10)
}

// createTemp creates a randomly named file and returns an open handle.
// It is similar to [os.CreateTemp] except that file permissions can be
// specified, an empty dir argument means the current directory, and
// pattern is used as a literal filename prefix, with the random string
// always appended to the end of pattern.
func createTemp(dir, pattern string, perm os.FileMode) (*os.File, error) {
	prefix := filepath.Join(dir, pattern+patternInfix)
	for range 10000 {
		name := prefix + nextRandom()
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if !errors.Is(err, os.ErrExist) {
			return f, err
		}
	}
	return nil, wrapErr("createtemp", prefix+"*", os.ErrExist)
}

// createTempInRoot creates a randomly named file within the given [os.Root]
// and returns an open handle. It is similar to [os.CreateTemp] except that
// file permissions can be specified, root replaces the dir argument, and
// pattern is used as a literal filename prefix, with the random string
// always appended to the end of pattern.
func createTempInRoot(root *os.Root, pattern string, perm os.FileMode) (*os.File, error) {
	prefix := pattern + patternInfix
	for range 10000 {
		name := prefix + nextRandom()
		f, err := root.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if !errors.Is(err, os.ErrExist) {
			return f, err
		}
	}
	return nil, wrapErr("createtemp", filepath.Join(root.Name(), prefix+"*"), os.ErrExist)
}

// MkdirTempInRoot creates a temporary directory within the given [os.Root]
// and returns its path relative to root. It is similar to [os.MkdirTemp]
// except that root replaces the dir argument, pattern must be a relative
// path within root and the random string is always appended to the end
// of pattern. The parent directory of pattern must exist.
func MkdirTempInRoot(root *os.Root, pattern string) (string, error) {
	for range 10000 {
		name := pattern + nextRandom()
		err := root.Mkdir(name, 0o700)
		if err == nil {
			return name, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if errors.Is(err, os.ErrNotExist) {
			if dir := filepath.Dir(pattern); dir != "." {
				if _, err := root.Stat(dir); errors.Is(err, os.ErrNotExist) {
					return "", err
				}
			}
		}
		return "", err
	}
	return "", wrapErr("mkdirtemp", filepath.Join(root.Name(), pattern+"*"), os.ErrExist)
}
