//go:build !linux

package storage

import "os"

// Windows i mac
func datasync(f *os.File) error {
	return f.Sync()
}
