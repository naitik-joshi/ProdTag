package core

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestActivityKeepsNewestEntries(t *testing.T) {
	isolateDirs(t)
	total := activityKeep + activitySlack + 5
	for i := 0; i < total; i++ {
		if err := AppendActivity(RecentEventRecord{ID: fmt.Sprint(i)}); err != nil {
			t.Fatal(err)
		}
	}
	records, err := ReadActivity(total)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != activityKeep+5 || records[0].ID != fmt.Sprint(total-1) {
		t.Fatalf("kept %d, newest %q", len(records), records[0].ID)
	}
	if err := ClearActivity(); err != nil {
		t.Fatal(err)
	}
	if records, _ := ReadActivity(10); len(records) != 0 {
		t.Fatalf("after clear: %d", len(records))
	}
}

func TestActivitySurvivesConcurrentWritersAndDamage(t *testing.T) {
	isolateDirs(t)
	path, _ := ActivityPath()
	if err := os.WriteFile(path, []byte("{\"id\":\"half\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const count = 40
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := AppendActivity(RecentEventRecord{ID: fmt.Sprint(i)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if records, err := ReadActivity(count * 2); err != nil || len(records) != count {
		t.Fatalf("records=%d err=%v", len(records), err)
	}
}
