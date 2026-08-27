package agent

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var ErrAlreadyRunning = errors.New("prodtag agent is already running")

type lockHandle struct {
	path string
	pid  int
}

func acquireLock(path string) (*lockHandle, error) {
	pid := os.Getpid()
	for attempt := 0; attempt < 2; attempt++ {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_, writeErr := fmt.Fprintf(file, "%d\n", pid)
			closeErr := file.Close()
			if writeErr != nil {
				_ = os.Remove(path)
				return nil, writeErr
			}
			if closeErr != nil {
				_ = os.Remove(path)
				return nil, closeErr
			}
			return &lockHandle{path: path, pid: pid}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		existing, state := inspectLock(path)
		if state == "running" || state == "starting" {
			return nil, fmt.Errorf("%w (pid %d)", ErrAlreadyRunning, existing)
		}
		if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return nil, removeErr
		}
	}
	return nil, ErrAlreadyRunning
}

func inspectLock(path string) (int, string) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, "missing"
	}
	if err != nil {
		return 0, "stale"
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, "stale"
	}
	if processAlive(pid) {
		return pid, "running"
	}
	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < 3*time.Second {
		return pid, "starting"
	}
	return pid, "stale"
}

func (lock *lockHandle) release() {
	data, err := os.ReadFile(lock.path)
	if err == nil && strings.TrimSpace(string(data)) == strconv.Itoa(lock.pid) {
		_ = os.Remove(lock.path)
	}
}
