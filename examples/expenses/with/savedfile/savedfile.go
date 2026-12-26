// Package savedfile reads and writes expenses.json. A file it can't keep
// whole is refused, so that writing never drops anything from it.
package savedfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"expenses/ledger"
)

// Read gives the expenses saved at path, none when there is no file.
func Read(path string) ([]ledger.Expense, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	list, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return list, nil
}

// Update saves what change makes of the saved expenses. On an error the file
// stays as it was. Only one Update of a file runs at a time: the others fail.
func Update(path string, change func([]ledger.Expense) ([]ledger.Expense, error)) error {
	target, err := followLink(path)
	if err != nil {
		return err
	}
	// The lock file is also the new file, renamed over the old one when whole.
	lock := target + ".lock"
	file, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s exists: another add or remove is running, or one was stopped; if none is running, delete that file", lock)
	}
	if err != nil {
		return err
	}
	if err := replace(target, file, change); err != nil {
		file.Close() // may be closed already
		return errors.Join(err, os.Remove(lock))
	}
	syncFolder(filepath.Dir(target))
	return nil
}

// A rename over a link would leave the file it points to out of date.
func followLink(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && info.Mode()&fs.ModeSymlink == 0 {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(path)
}

func replace(target string, file *os.File, change func([]ledger.Expense) ([]ledger.Expense, error)) error {
	list, err := Read(target)
	if err != nil {
		return err
	}
	list, err = change(list)
	if err != nil {
		return err
	}
	data, err := encode(list)
	if err != nil {
		return err
	}
	if err := keepPermissions(target, file); err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), target)
}

func keepPermissions(target string, file *os.File) error {
	info, err := os.Stat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return file.Chmod(info.Mode().Perm())
}

// Makes the rename survive a power cut where the system can. An error is not
// reported: the expense is saved by now, and adding it again would double it.
func syncFolder(path string) {
	folder, err := os.Open(path)
	if err != nil {
		return
	}
	defer folder.Close()
	_ = folder.Sync()
}
