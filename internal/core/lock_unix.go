//go:build !windows

package core

import (
	"errors"
	"os"
	"syscall"
)

// tryLockFile takes an exclusive advisory lock. The kernel drops it when the
// process exits for any reason, so a crash can never leave a stale lock behind.
func tryLockFile(file *os.File) (bool, error) {
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, syscall.EINTR):
			continue
		case errors.Is(err, syscall.EWOULDBLOCK):
			return false, nil
		default:
			return false, err
		}
	}
}

func unlockFile(file *os.File) { _ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN) }

func replaceFile(from, to string) error { return os.Rename(from, to) }
