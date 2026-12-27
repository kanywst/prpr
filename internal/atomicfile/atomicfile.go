// Package atomicfile writes the private files prpr keeps on disk.
package atomicfile

import (
	"os"
	"path/filepath"
)

// Write replaces path with data in one step, so a crash mid-write cannot leave
// a torn file behind. The file, and any directory it needs, are readable only
// by the user.
func Write(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".prpr-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
