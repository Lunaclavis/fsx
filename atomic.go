package fsx

// Rename is similar to [os.Rename] but attempts to preserve file
// attributes and ACLs on Windows.
func Rename(oldpath, newpath string) error {
	return rename(oldpath, newpath)
}
