package integrations

import (
	"ProdTag/internal/core"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func profileWith(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestProfileBlockRoundTrip(t *testing.T) {
	block := MarkerStart + "\nsource x\n" + MarkerEnd
	for name, original := range map[string]string{"typical": "export KEEP=this\nalias ll='ls -la'\n", "empty": "", "several lines": "a\n\n\nb\n"} {
		t.Run(name, func(t *testing.T) {
			path := profileWith(t, original)
			for i := 0; i < 2; i++ {
				if err := InstallMarkedBlock(path, block); err != nil {
					t.Fatal(err)
				}
			}
			if got := read(t, path); strings.Count(got, MarkerStart) != 1 || !strings.HasPrefix(got, strings.TrimRight(original, "\n")) {
				t.Fatalf("after install: %q", got)
			}
			if err := RemoveMarkedBlock(path); err != nil {
				t.Fatal(err)
			}
			if got := read(t, path); got != original {
				t.Fatalf("after removal: %q, want %q", got, original)
			}
		})
	}
}

func TestProfileBlockUpdatesInPlace(t *testing.T) {
	old := MarkerStart + "\nexport OLD=1\n" + MarkerEnd
	path := profileWith(t, "before\n\n"+old+"\nafter\n")
	block := MarkerStart + "\nnew\n" + MarkerEnd
	if err := InstallMarkedBlock(path, block); err != nil {
		t.Fatal(err)
	}
	if got, want := read(t, path), "before\n\n"+block+"\nafter\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDamagedBlockIsLeftAlone(t *testing.T) {
	for _, content := range []string{"keep\n" + MarkerStart + "\n", MarkerEnd + "\n" + MarkerStart, MarkerStart + MarkerStart + MarkerEnd} {
		path := profileWith(t, content)
		if DetectMarkerState(path) != ProfilePartial {
			t.Errorf("%q not detected", content)
		}
		if InstallMarkedBlock(path, "x") == nil || RemoveMarkedBlock(path) == nil {
			t.Errorf("%q was edited", content)
		}
		if got := read(t, path); got != content {
			t.Errorf("content changed to %q", got)
		}
	}
}

// A leftover block must never break a terminal after ProdTag is deleted.
func TestProfileBlockIsSafeWhenFilesAreGone(t *testing.T) {
	paths := core.AppDataPaths{ZshScript: "/gone/it's/prodtag.zsh", BashScript: "/gone/it's/prodtag.bash"}
	for _, item := range shells() {
		executable, err := exec.LookPath(item.executables[0])
		if err != nil || item.powerShell {
			continue
		}
		output, err := exec.Command(executable, "-c", item.block(paths)+"\necho status=$?").CombinedOutput()
		if err != nil || string(output) != "status=0\n" {
			t.Errorf("%s: %q, %v", item.id, output, err)
		}
	}
}

func TestBashUsesTheProfileTheShellReads(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS login shells")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	bash, err := findShell("bash")
	if err != nil {
		t.Fatal(err)
	}
	expect := func(want string) {
		t.Helper()
		if got, _, err := bash.profile("/bin/bash"); err != nil || filepath.Base(got) != want {
			t.Errorf("profile = %q, %v; want %s", got, err, want)
		}
	}
	expect(".bash_profile")
	// Creating .bash_profile here would stop bash from reading .profile.
	if err := os.WriteFile(filepath.Join(home, ".profile"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	expect(".profile")
}

func TestZshHonoursZDOTDIR(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", "") // Restores the original afterwards.
	_ = os.Unsetenv("ZDOTDIR")
	if got := zshConfigDir(zsh, home); got != home {
		t.Errorf("default = %q", got)
	}
	dots := filepath.Join(home, "dots")
	if err := os.WriteFile(filepath.Join(home, ".zshenv"), []byte("ZDOTDIR="+dots+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := zshConfigDir(zsh, home); got != dots {
		t.Errorf("with .zshenv = %q, want %q", got, dots)
	}
}
