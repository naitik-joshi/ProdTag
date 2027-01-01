// Package runtimefiles installs the pieces that run without the desktop app:
// the agent, the helper and the shell hooks. They live in the user's app data
// folder so they keep working if the app is moved, and need no admin rights.
package runtimefiles

import (
	"ProdTag/internal/core"
	"ProdTag/scripts"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"
)

// Source holds the prebuilt binaries as agent.gz and helper.gz. Only the
// desktop app sets it, so the agent and helper never embed each other.
var Source fs.FS

type binary struct{ source, pkg, target string }

func binaries(paths core.AppDataPaths) []binary {
	return []binary{{"agent.gz", "./cmd/prodtag-agent", paths.AgentBinary}, {"helper.gz", "./cmd/prodtag-helper", paths.HelperBinary}}
}

// Installed reports whether both binaries are in place and executable.
func Installed(paths core.AppDataPaths) bool {
	for _, item := range binaries(paths) {
		info, err := os.Stat(item.target)
		if err != nil || info.IsDir() || (runtime.GOOS != "windows" && info.Mode()&0o111 == 0) {
			return false
		}
	}
	return true
}

// Outdated reports whether installed files came from a different app version.
// Without bundled binaries (a development run) there is nothing to compare.
func Outdated(paths core.AppDataPaths) bool {
	if !bundled() {
		return false
	}
	installed, err := os.ReadFile(paths.RuntimeVersionFile)
	return err != nil || strings.TrimSpace(string(installed)) != fingerprint(paths)
}

// Install writes every runtime file, replacing older versions.
func Install(paths core.AppDataPaths) error {
	if err := core.EnsureAppData(); err != nil {
		return err
	}
	if err := installScripts(paths); err != nil {
		return err
	}
	if !bundled() {
		return buildFromSource(paths)
	}
	for _, item := range binaries(paths) {
		data, err := readBinary(item.source)
		if err != nil {
			return fmt.Errorf("unpack %s: %w", item.source, err)
		}
		if err := replaceExecutable(item.target, data); err != nil {
			return err
		}
	}
	// Systems scan a new program on its first launch, which can take half a
	// second. Doing that now keeps the first sound from being late.
	warmUp := exec.Command(paths.HelperBinary, "version")
	core.HideWindow(warmUp)
	_ = warmUp.Run()
	return core.WriteFileAtomic(paths.RuntimeVersionFile, []byte(fingerprint(paths)+"\n"), 0o600, false)
}

func bundled() bool {
	if Source == nil {
		return false
	}
	for _, name := range []string{"agent.gz", "helper.gz"} {
		if _, err := fs.Stat(Source, name); err != nil {
			return false
		}
	}
	return true
}

// fingerprint changes whenever any runtime file, or where it is installed,
// changes.
func fingerprint(paths core.AppDataPaths) string {
	hash := sha256.New()
	for _, name := range []string{"agent.gz", "helper.gz"} {
		data, _ := fs.ReadFile(Source, name)
		_, _ = hash.Write(data)
	}
	for _, script := range scriptTargets(paths) {
		data, _ := renderScript(script, paths)
		_, _ = hash.Write(data)
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func readBinary(name string) ([]byte, error) {
	data, err := fs.ReadFile(Source, name)
	if err != nil {
		return nil, err
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(reader)
}

// replaceExecutable also works while the old file is running. Windows refuses
// to overwrite a running program but allows renaming it out of the way.
func replaceExecutable(target string, data []byte) error {
	err := core.WriteFileAtomic(target, data, 0o700, false)
	if err == nil || runtime.GOOS != "windows" {
		return err
	}
	old := target + ".old"
	_ = os.Remove(old)
	if renameErr := os.Rename(target, old); renameErr != nil {
		return err
	}
	return core.WriteFileAtomic(target, data, 0o700, false)
}

func scriptTargets(paths core.AppDataPaths) []string {
	return []string{paths.ZshScript, paths.BashScript, paths.PowerShellScript}
}

func installScripts(paths core.AppDataPaths) error {
	for _, target := range scriptTargets(paths) {
		data, err := renderScript(target, paths)
		if err != nil {
			return err
		}
		if err := core.WriteFileAtomic(target, data, 0o600, false); err != nil {
			return err
		}
	}
	return nil
}

// renderScript fills in absolute paths, so activating a shell is one plain
// `source` command.
func renderScript(target string, paths core.AppDataPaths) ([]byte, error) {
	data, err := scripts.Files.ReadFile(filepath.Base(target))
	if err != nil {
		return nil, err
	}
	quote := ShellQuote
	if target == paths.PowerShellScript {
		quote = PowerShellQuote
	}
	return []byte(strings.NewReplacer("@PRODTAG_HELPER@", quote(paths.HelperBinary), "@PRODTAG_FILTER@", quote(paths.ShellFilterFile)).Replace(string(data))), nil
}

func ShellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'" }

// PowerShellQuote writes other characters as [char] codes. Windows PowerShell
// reads scripts in the system's old code page, which would break a path such as
// C:\Users\José, and PowerShell also takes curly quotes for string ends.
func PowerShellQuote(value string) string {
	var quoted strings.Builder
	ascii := true
	for _, unit := range utf16.Encode([]rune(value)) {
		switch {
		case unit == '\'':
			quoted.WriteString("''")
		case unit < 0x80:
			quoted.WriteByte(byte(unit))
		default:
			ascii = false
			fmt.Fprintf(&quoted, "'+[char]0x%X+'", unit)
		}
	}
	if ascii {
		return "'" + quoted.String() + "'"
	}
	return "('" + quoted.String() + "')"
}

// buildFromSource supports `wails dev` and tests inside a checkout.
func buildFromSource(paths core.AppDataPaths) error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	for _, item := range binaries(paths) {
		tmp := item.target + ".build"
		cmd := exec.Command("go", "build", "-o", tmp, item.pkg)
		cmd.Dir = root
		core.HideWindow(cmd)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("build %s: %w: %s", item.pkg, err, strings.TrimSpace(string(output)))
		}
		if err := os.Rename(tmp, item.target); err != nil {
			return err
		}
	}
	return nil
}

func projectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "cmd", "prodtag-agent")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("this build of ProdTag is missing its background files; reinstall ProdTag")
		}
		dir = parent
	}
}
