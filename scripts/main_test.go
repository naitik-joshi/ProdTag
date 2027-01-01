package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const logVariable = "PRODTAG_TEST_LOG"

// helper stands in for prodtag-helper. It is a copy of this test program, which
// logs its arguments when a shell under test starts it. All tests share one
// copy because macOS scans every new executable on its first launch.
var helper string

func TestMain(m *testing.M) {
	if log := os.Getenv(logVariable); log != "" {
		os.Exit(actAsHelper(log, os.Args[1:]))
	}
	dir, err := os.MkdirTemp("", "prodtag-shell-test")
	if err != nil {
		panic(err)
	}
	if err := installHelper(dir); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func installHelper(dir string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	helper = filepath.Join(dir, "it's helper")
	if runtime.GOOS == "windows" {
		helper += ".exe"
	}
	if err := os.WriteFile(helper, data, 0o700); err != nil {
		return err
	}
	cmd := exec.Command(helper, "exit", "0")
	cmd.Env = append(os.Environ(), logVariable+"="+filepath.Join(dir, "warm-up"))
	return cmd.Run()
}

// actAsHelper also answers "exit <code>", for a program with a known exit code.
func actAsHelper(log string, args []string) int {
	if len(args) >= 2 && args[0] == "exit" {
		code, _ := strconv.Atoi(args[1])
		return code
	}
	file, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return 1
	}
	defer file.Close()
	// One write per call, so parallel launches cannot interleave.
	line := strings.ReplaceAll(strings.Join(args, "|")+"|", "\n", " ") + "\n"
	if _, err := file.WriteString(line); err != nil {
		return 1
	}
	return 0
}
