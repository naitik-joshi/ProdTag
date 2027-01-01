package runtimefiles

import (
	"ProdTag/internal/core"
	"bytes"
	"compress/gzip"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

func bundle(t *testing.T, content string) fs.FS {
	t.Helper()
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	_, _ = writer.Write([]byte(content))
	_ = writer.Close()
	return fstest.MapFS{"agent.gz": {Data: buffer.Bytes()}, "helper.gz": {Data: buffer.Bytes()}}
}

func isolate(t *testing.T) core.AppDataPaths {
	t.Helper()
	root := filepath.Join(t.TempDir(), "it's home")
	t.Setenv("HOME", root)
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	t.Cleanup(func() { Source = nil })
	paths, err := core.GetAppDataPaths()
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// The packaged app has no source checkout or Go toolchain to fall back on.
func TestInstallAndUpgradeFromBundle(t *testing.T) {
	paths := isolate(t)
	t.Chdir(t.TempDir())
	Source = bundle(t, "version one")
	if Installed(paths) || !Outdated(paths) {
		t.Fatal("nothing should be installed yet")
	}
	if err := Install(paths); err != nil {
		t.Fatal(err)
	}
	if !Installed(paths) || Outdated(paths) {
		t.Fatalf("installed=%t outdated=%t", Installed(paths), Outdated(paths))
	}
	if info, err := os.Stat(paths.HelperBinary); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o700) {
		t.Fatalf("helper = %v, %v", info, err)
	}

	Source = bundle(t, "version two")
	if !Outdated(paths) {
		t.Fatal("new bundle not noticed")
	}
	if err := Install(paths); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(paths.AgentBinary); string(data) != "version two" {
		t.Fatalf("agent = %q", data)
	}
}

func TestInstallWithoutBundleOrSourceExplainsItself(t *testing.T) {
	paths := isolate(t)
	t.Chdir(t.TempDir())
	if err := Install(paths); err == nil || !strings.Contains(err.Error(), "reinstall") {
		t.Fatalf("err = %v", err)
	}
}

func TestScriptsGetQuotedAbsolutePaths(t *testing.T) {
	paths := isolate(t)
	for target, quoted := range map[string]string{paths.ZshScript: ShellQuote(paths.HelperBinary), paths.BashScript: ShellQuote(paths.ShellFilterFile), paths.PowerShellScript: PowerShellQuote(paths.HelperBinary)} {
		data, err := renderScript(target, paths)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "@PRODTAG_") || !strings.Contains(string(data), quoted) {
			t.Errorf("%s was not filled in", filepath.Base(target))
		}
	}
}

func TestPowerShellQuoteStaysASCII(t *testing.T) {
	for value, want := range map[string]string{
		`C:\it's`:        `'C:\it''s'`,
		`C:\José\bin`:    `('C:\Jos'+[char]0xE9+'\bin')`,
		"a\u2019b":       `('a'+[char]0x2019+'b')`,
		"\U0001F3B5.ps1": `(''+[char]0xD83C+''+[char]0xDFB5+'.ps1')`,
	} {
		if got := PowerShellQuote(value); got != want {
			t.Errorf("%q = %s, want %s", value, got, want)
		}
	}
}
