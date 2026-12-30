package book

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const lockWait = 5 * time.Second

// lock keeps two programs from adding at once, which would lose one expense.
// A lock file works on every system, unlike the locks of the standard library.
func lock(path string) (unlock func(), err error) {
	for start := time.Now(); ; time.Sleep(10 * time.Millisecond) {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			file.Close()
			return func() { os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if time.Since(start) > lockWait {
			return nil, fmt.Errorf("another expenses is saving; if none is running, delete %s", path)
		}
	}
}

// replace puts data in the file all at once: a save that stops halfway,
// as on a full disk, leaves the old content. Links and permissions stay.
func replace(path string, data []byte) error {
	mode := fs.FileMode(0o644)
	if target, err := filepath.EvalSymlinks(path); err == nil {
		info, err := os.Stat(target)
		if err != nil {
			return err
		}
		path, mode = target, info.Mode().Perm()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".expenses-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // finds nothing once renamed
	if err := fill(temp, data, mode); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

func fill(file *os.File, data []byte, mode fs.FileMode) error {
	_, err := file.Write(data)
	return errors.Join(err, file.Chmod(mode), file.Sync(), file.Close())
}
