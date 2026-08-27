package agentmgr

import (
	"ProdTag/internal/core"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartupTemplatesContainOnlyAgentCommand(t *testing.T) {
	path := "/tmp/ProdTag/bin/prodtag-agent"
	plist := MacLaunchAgentPlist(path)
	if !strings.Contains(plist, path) || !strings.Contains(plist, "<string>run</string>") {
		t.Fatalf("plist=%s", plist)
	}
	desktop := LinuxAutostartDesktop(path)
	if !strings.Contains(desktop, `Exec="`+path+`" run`) || strings.Contains(desktop, "sudo") {
		t.Fatalf("desktop=%s", desktop)
	}
	if value := WindowsRunValue(`C:\Users\Test\ProdTag\prodtag-agent.exe`); value != `"C:\Users\Test\ProdTag\prodtag-agent.exe" run` {
		t.Fatalf("run value=%s", value)
	}
}

func TestInspectReportsStoppedAndStaleAgent(t *testing.T) {
	dir := t.TempDir()
	paths := core.AppDataPaths{
		AgentBinary:   filepath.Join(dir, "bin", "prodtag-agent"),
		AgentEndpoint: filepath.Join(dir, "agent.sock"),
		AgentLockFile: filepath.Join(dir, "agent.pid"),
	}
	status := inspect(paths)
	if status.Running || status.LockState != "missing" || !status.FallbackAvailable {
		t.Fatalf("stopped status = %+v", status)
	}
	if err := os.WriteFile(paths.AgentLockFile, []byte("999999999"), 0o600); err != nil {
		t.Fatal(err)
	}
	status = inspect(paths)
	if status.Running || status.LockState != "stale" {
		t.Fatalf("stale status = %+v", status)
	}
}
