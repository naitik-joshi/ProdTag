package core

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const lockWait = 3 * time.Second

// FileLock is an exclusive cross-process lock held until Release or exit.
type FileLock struct{ file *os.File }

// TryLock returns (nil, nil) when another holder owns the lock.
func TryLock(path string) (*FileLock, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	locked, err := tryLockFile(file)
	if err != nil || !locked {
		_ = file.Close()
		return nil, err
	}
	return &FileLock{file: file}, nil
}

// WriteString replaces the lock file's content, e.g. with the owner's PID.
func (lock *FileLock) WriteString(value string) error {
	if err := lock.file.Truncate(0); err != nil {
		return err
	}
	_, err := lock.file.WriteAt([]byte(value), 0)
	return err
}

func (lock *FileLock) Release() {
	if lock == nil || lock.file == nil {
		return
	}
	unlockFile(lock.file)
	_ = lock.file.Close()
	lock.file = nil
}

// withFileLock serialises action across processes. The lock file is left in
// place on purpose: unlinking it would let two holders lock different inodes.
func withFileLock(path string, action func() error) error {
	deadline := time.Now().Add(lockWait)
	for {
		lock, err := TryLock(path)
		if err != nil {
			return err
		}
		if lock != nil {
			defer lock.Release()
			return action()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s is busy", filepath.Base(path))
		}
		time.Sleep(4 * time.Millisecond)
	}
}
