package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const activityFileName = "handled-events.jsonl"

// The activity log keeps the newest activityKeep entries and is only rewritten
// once it has grown by activitySlack, so most events are a single append.
const (
	activityKeep  = 300
	activitySlack = 100
)

func ActivityPath() (string, error) {
	paths, err := GetAppDataPaths()
	if err != nil {
		return "", err
	}
	return filepath.Join(paths.LogsDir, activityFileName), nil
}

func AppendActivity(record RecentEventRecord) error {
	path, err := ActivityPath()
	if err != nil {
		return err
	}
	line, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return withFileLock(path+".lock", func() error {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		_, err = file.Write(append(line, '\n'))
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
		return trimActivity(path)
	})
}

func trimActivity(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := activityLines(data)
	if len(lines) < activityKeep+activitySlack {
		return nil
	}
	kept := append(bytes.Join(lines[len(lines)-activityKeep:], []byte("\n")), '\n')
	return WriteFileAtomic(path, kept, 0o600, false)
}

func activityLines(data []byte) [][]byte {
	data = bytes.TrimRight(data, "\n")
	if len(data) == 0 {
		return nil
	}
	return bytes.Split(data, []byte("\n"))
}

// ReadActivity returns up to limit events, newest first. Damaged lines are
// skipped.
func ReadActivity(limit int) ([]RecentEventRecord, error) {
	path, err := ActivityPath()
	if err != nil {
		return nil, err
	}
	records := []RecentEventRecord{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return records, nil
	}
	if err != nil {
		return nil, err
	}
	lines := activityLines(data)
	for i := len(lines) - 1; i >= 0 && len(records) < limit; i-- {
		var record RecentEventRecord
		if json.Unmarshal(lines[i], &record) == nil && record.ID != "" {
			records = append(records, record)
		}
	}
	return records, nil
}

// DropUnmatchedActivity erases commands that matched no rule. Versions before
// 1.0 logged every command, in a file other users could read; rewriting it also
// makes it private.
func DropUnmatchedActivity() error {
	path, err := ActivityPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return withFileLock(path+".lock", func() error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		kept := []byte{}
		for _, line := range activityLines(data) {
			var record RecentEventRecord
			if json.Unmarshal(line, &record) == nil && record.Matched {
				kept = append(append(kept, line...), '\n')
			}
		}
		if len(kept) == len(data) {
			return nil
		}
		return WriteFileAtomic(path, kept, 0o600, false)
	})
}

func ClearActivity() error {
	path, err := ActivityPath()
	if err != nil {
		return err
	}
	return withFileLock(path+".lock", func() error {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
}
