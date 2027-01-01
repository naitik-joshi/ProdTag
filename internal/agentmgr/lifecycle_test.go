//go:build !windows

package agentmgr

import (
	"ProdTag/internal/runtimefiles"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestAgentLifecycle drives a real agent process built from this checkout.
func TestAgentLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the real agent")
	}
	gopath, gocache := goEnv(t, "GOPATH"), goEnv(t, "GOCACHE")
	paths := isolate(t)
	// The build must not land in the throwaway home folder.
	t.Setenv("GOPATH", gopath)
	t.Setenv("GOCACHE", gocache)
	if err := runtimefiles.Install(paths); err != nil {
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

	// A crash leaves the lock file and the socket behind.
	if err := syscall.Kill(first.PID, syscall.SIGKILL); err != nil {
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
