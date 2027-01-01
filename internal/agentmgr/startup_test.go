package agentmgr

import (
	"ProdTag/internal/agentipc"
	"ProdTag/internal/core"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolate(t *testing.T) core.AppDataPaths {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	if err := core.EnsureAppData(); err != nil {
		t.Fatal(err)
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func TestStartupTemplates(t *testing.T) {
	plist := MacLaunchAgentPlist("/Users/a&b/ProdTag/bin/prodtag-agent")
	if err := xml.Unmarshal([]byte(plist), new(struct{ XMLName xml.Name })); err != nil || !strings.Contains(plist, "a&amp;b") || !strings.Contains(plist, "<string>run</string>") {
		t.Fatalf("plist is not valid: %v\n%s", err, plist)
	}
	if desktop := LinuxAutostartDesktop("/tmp/agent"); !strings.Contains(desktop, `Exec="/tmp/agent" run`) {
		t.Fatalf("desktop = %s", desktop)
	}
	if value := WindowsRunValue(`C:\P T\agent.exe`); value != `"C:\P T\agent.exe" run` {
		t.Fatalf("run value = %s", value)
	}
}

func TestStatusTellsStoppedFromUnresponsive(t *testing.T) {
	paths := isolate(t)
	// A leftover PID file with nobody holding the lock is simply "stopped".
	if err := os.WriteFile(paths.AgentLockFile, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	status, err := Status()
	if err != nil || status.Running || status.State != agentipc.StateStopped || status.PID != 0 {
		t.Fatalf("status = %+v, %v", status, err)
	}
	lock, err := core.TryLock(paths.AgentLockFile)
	if err != nil || lock == nil {
		t.Fatal(err)
	}
	defer lock.Release()
	if err := lock.WriteString("4242\n"); err != nil {
		t.Fatal(err)
	}
	if status, _ = Status(); status.State != agentipc.StateUnresponsive || status.PID != 4242 {
		t.Fatalf("status = %+v", status)
	}
}

func TestSyncInstallsNothingUntilSetUp(t *testing.T) {
	paths := isolate(t)
	if err := Sync(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(paths.AgentBinary); err == nil {
		t.Fatal("Sync installed the agent without the user asking")
	}
}
