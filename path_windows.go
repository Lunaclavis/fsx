//go:build windows

package fsx

import (
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

const msgSymlinkNotAllowed string = "refusing to follow reparse point in final component"

func isSep(c byte) bool {
	return os.IsPathSeparator(c)
}

func getwd() string {
	dir, err := syscall.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

func fixLongPath(path string) string {
	const shortLimit int = 248

	if len(path) >= 4 {
		if path[:4] == `\??\` {
			return path
		}
		if isSep(path[0]) && isSep(path[1]) && path[2] == '?' && isSep(path[3]) {
			return path
		}
	}

	pathLength := len(path)
	if !filepath.IsAbs(path) {
		dir := getwd()
		pathLength += len(dir) + 1
	}

	if pathLength < shortLimit {
		return path
	}

	var isUNC, isDevice bool
	if len(path) >= 2 && isSep(path[0]) && isSep(path[1]) {
		if len(path) >= 4 && path[2] == '.' && isSep(path[3]) {
			isDevice = true
		} else {
			isUNC = true
		}
	}

	var prefix []uint16
	switch {
	case isUNC:
		prefix = []uint16{'\\', '\\', '?', '\\', 'U', 'N', 'C', '\\'}
	case isDevice:
	default:
		prefix = []uint16{'\\', '\\', '?', '\\'}
	}

	p, err := syscall.UTF16FromString(path)
	if err != nil {
		return path
	}

	l := len(prefix)
	n := uint32(pathLength) + 1
	var buf []uint16

	for {
		buf = make([]uint16, n+uint32(l))
		n, err = syscall.GetFullPathName(&p[0], n, &buf[l], nil)
		if err != nil {
			return path
		}
		if n <= uint32(len(buf)-l) {
			buf = buf[:n+uint32(l)]
			break
		}
	}

	if isUNC {
		buf = buf[2:]
	}

	copy(buf, prefix)
	return syscall.UTF16ToString(buf)
}

func getFileAttrs(file *os.File) (uint32, error) {
	conn, err := file.SyscallConn()
	if err != nil {
		return 0, err
	}

	var info windows.ByHandleFileInformation
	var infoErr error
	if err := conn.Control(func(fd uintptr) {
		infoErr = windows.GetFileInformationByHandle(windows.Handle(fd), &info)
	}); err != nil {
		return 0, err
	}
	if infoErr != nil {
		return 0, infoErr
	}

	return info.FileAttributes, nil
}

func ensureOpen(file *os.File, trunc bool) (*os.File, error) {
	attrs, err := getFileAttrs(file)
	if err != nil {
		file.Close()
		return nil, wrapErr("open", file.Name(), err)
	}

	if attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		file.Close()
		return nil, wrapErr("open", file.Name(), ErrSymlinkNotAllowed)
	}

	if trunc {
		if err := file.Truncate(0); err != nil {
			file.Close()
			if p, ok := err.(*os.PathError); ok {
				p.Op = "open"
			}
			return nil, err
		}
	}

	return file, nil
}

func openFile(path string, flag int, perm os.FileMode) (*os.File, error) {
	trunc := flag&os.O_TRUNC != 0
	if trunc {
		flag &^= os.O_TRUNC | os.O_APPEND
	}

	f, err := os.OpenFile(path, flag|windows.O_FILE_FLAG_OPEN_REPARSE_POINT, perm)
	if err != nil {
		return nil, err
	}

	return ensureOpen(f, trunc)
}

func openFileInRoot(root *os.Root, path string, flag int, perm os.FileMode) (*os.File, error) {
	trunc := flag&os.O_TRUNC != 0
	if trunc {
		flag &^= os.O_TRUNC | os.O_APPEND
	}

	f, err := root.OpenFile(path, flag|windows.O_FILE_FLAG_OPEN_REPARSE_POINT, perm)
	if err != nil {
		return nil, err
	}

	return ensureOpen(f, trunc)
}
