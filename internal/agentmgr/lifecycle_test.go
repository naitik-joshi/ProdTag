package agentmgr

import (
	"ProdTag/internal/core"
	"ProdTag/internal/runtimefiles"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestAgentLifecycle drives a real agent process built from this checkout.
func TestAgentLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the real agent")
	}
	if runtime.GOOS == "windows" && os.Getenv("CI") == "" {
		t.Skip("changes this account's real login items, which Windows keeps in the registry")
	}
	gopath, gocache := goEnv(t, "GOPATH"), goEnv(t, "GOCACHE")
	paths := isolate(t)
	// The build must not land in the throwaway home folder.
	t.Setenv("GOPATH", gopath)
	t.Setenv("GOCACHE", gocache)
	if err := runtimefiles.Install(paths); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("build the agent: %v", err)
		}
		t.Skipf("the agent cannot be built here: %v", err)
	}
	t.Cleanup(func() { _, _ = Stop() })

	// Not running and not set to start at login: opening the app leaves it off.
	if err := Sync(); err != nil {
		t.Fatal(err)
	}
	if status, _ := Status(); status.Running {
		t.Fatal("Sync started an agent nobody asked for")
	}

	status, err := SetLaunchAtLogin(true)
	if err != nil || !status.LaunchAtLogin || status.Running {
		t.Fatalf("launch at login: %+v, %v", status, err)
	}
	if err := Sync(); err != nil {
		t.Fatal(err)
	}
	first, err := Status()
	if err != nil || !first.Running || first.PID == 0 {
		t.Fatalf("Sync did not start the agent: %+v, %v", first, err)
	}
	if again, err := Start(); err != nil || again.PID != first.PID {
		t.Fatalf("a second Start gave process %d instead of %d, %v", again.PID, first.PID, err)
	}

	exitCode := 0
	if result, err := Emit(core.TerminalEvent{Command: "true", ExitCode: &exitCode}); err != nil || result.Matched {
		t.Fatalf("event through the agent: %+v, %v", result, err)
	}

	// A crash leaves the lock file and, outside Windows, the socket behind.
	process, err := os.FindProcess(first.PID)
	if err == nil {
		err = process.Kill()
	}
	if err != nil {
		t.Fatal(err)
	}
	if !waitUntil(3*time.Second, func() bool { status, _ := Status(); return !status.Running && status.PID == 0 }) {
		t.Fatal("a crashed agent still looks alive")
	}
	if err := Sync(); err != nil {
		t.Fatal(err)
	}
	second, _ := Status()
	if !second.Running || second.PID == first.PID {
		t.Fatalf("not recovered after a crash: %+v", second)
	}

	if status, err = Stop(); err != nil || status.Running {
		t.Fatalf("stop: %+v, %v", status, err)
	}
	if status, err = SetLaunchAtLogin(false); err != nil || status.LaunchAtLogin {
		t.Fatalf("login item left behind: %+v, %v", status, err)
	}
}

func goEnv(t *testing.T, name string) string {
	t.Helper()
	output, err := exec.Command("go", "env", name).Output()
	if err != nil {
		t.Skip("the Go toolchain is not on PATH")
	}
	return strings.TrimSpace(string(output))
}
