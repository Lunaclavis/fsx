//go:build windows

package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func getTempDirRoot(t *testing.T) (string, *os.Root) {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, root
}

func mustWriteFile(t *testing.T, root *os.Root, path, content string) {
	t.Helper()
	err := root.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}

func mustReadFile(t *testing.T, root *os.Root, path string) string {
	t.Helper()
	b, err := root.ReadFile(path)
	if err != nil {
		t.Fatalf("read file %s: %v", path, err)
	}
	return string(b)
}

func assertFileContent(t *testing.T, root *os.Root, path, want string) {
	t.Helper()
	if got := mustReadFile(t, root, path); got != want {
		t.Fatalf("file %s: content = %q, want: %q", path, got, want)
	}
}

func assertFileNotExist(t *testing.T, root *os.Root, path string) {
	t.Helper()
	_, err := root.Lstat(path)
	if err == nil {
		t.Fatalf("file %s should not exist", path)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lstat %s: %v", path, err)
	}
}

func TestAtomic_replaceFile_Replace(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	src := "src.txt"
	dst := "dst.txt"

	mustWriteFile(t, root, src, "new")
	mustWriteFile(t, root, dst, "old")

	err := replaceFile(filepath.Join(dir, src), filepath.Join(dir, dst))
	if err != nil {
		err = &os.LinkError{Op: "replace", Old: src, New: dst, Err: err}
		t.Fatal(err)
	}

	assertFileNotExist(t, root, src)
	assertFileContent(t, root, dst, "new")
}

func TestAtomic_replaceFile_MissingSrc(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	src := "src.txt"
	dst := "dst.txt"

	assertFileNotExist(t, root, src)
	mustWriteFile(t, root, dst, "old")

	err := replaceFile(filepath.Join(dir, src), filepath.Join(dir, dst))
	if err == nil {
		err = errors.New("expected error, got nil")
	}
	if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		err = &os.LinkError{Op: "replace", Old: src, New: dst, Err: err}
		t.Fatal(err)
	}

	assertFileNotExist(t, root, src)
	assertFileContent(t, root, dst, "old")
}

func TestAtomic_replaceFile_MissingDst(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	src := "src.txt"
	dst := "dst.txt"

	mustWriteFile(t, root, src, "new")
	assertFileNotExist(t, root, dst)

	err := replaceFile(filepath.Join(dir, src), filepath.Join(dir, dst))
	if err == nil {
		err = errors.New("expected error, got nil")
	}
	if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		err = &os.LinkError{Op: "replace", Old: src, New: dst, Err: err}
		t.Fatal(err)
	}

	assertFileContent(t, root, src, "new")
	assertFileNotExist(t, root, dst)
}

func TestAtomic_rename_ToNewPath(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	o := "o.txt"
	n := "n.txt"

	mustWriteFile(t, root, o, "data")
	assertFileNotExist(t, root, n)

	err := rename(filepath.Join(dir, o), filepath.Join(dir, n))
	if err != nil {
		t.Fatal(err)
	}

	assertFileNotExist(t, root, o)
	assertFileContent(t, root, n, "data")
}

func TestAtomic_rename_Replace(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	o := "o.txt"
	n := "n.txt"

	mustWriteFile(t, root, o, "new")
	mustWriteFile(t, root, n, "old")

	err := rename(filepath.Join(dir, o), filepath.Join(dir, n))
	if err != nil {
		t.Fatal(err)
	}

	assertFileNotExist(t, root, o)
	assertFileContent(t, root, n, "new")
}

func TestAtomic_rename_MissingSrc(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	o := "o.txt"
	n := "n.txt"

	assertFileNotExist(t, root, o)
	mustWriteFile(t, root, n, "data")

	err := rename(filepath.Join(dir, o), filepath.Join(dir, n))
	if err == nil {
		err = errors.New("expected error, got nil")
		err = &os.LinkError{Op: "rename", Old: o, New: n, Err: err}
		t.Fatal(err)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	assertFileNotExist(t, root, o)
	assertFileContent(t, root, n, "data")
}

func TestAtomic_rename_CaseOnly(t *testing.T) {
	dir, root := getTempDirRoot(t)
	defer root.Close()

	o := filepath.Join("case", "case.txt")
	n := filepath.Join("Case", "Case.txt")

	if err := root.Mkdir("case", 0o700); err != nil {
		t.Fatal(err)
	}

	mustWriteFile(t, root, o, "case")

	err := rename(filepath.Join(dir, o), filepath.Join(dir, n))
	if err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, root, n, "case")
}
