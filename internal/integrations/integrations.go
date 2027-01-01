// Package integrations connects ProdTag to the user's shells and checks that
// the whole chain from terminal to sound is working.
package integrations

import (
	"ProdTag/internal/core"
	"ProdTag/internal/runtimefiles"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Status describes one shell on this machine.
type Status struct {
	Shell       string `json:"shell"`
	DisplayName string `json:"displayName"`
	// Available means the shell is installed.
	Available bool `json:"available"`
	// Default marks the shell new terminals open with.
	Default      bool   `json:"default"`
	Connected    bool   `json:"connected"`
	ProfileState string `json:"profileState"`
	ProfilePath  string `json:"profilePath"`
	Problem      string `json:"problem"`
	// ActivateCommand connects a terminal that is already open.
	ActivateCommand string `json:"activateCommand"`
	PauseCommand    string `json:"pauseCommand"`
	DebugCommand    string `json:"debugCommand"`
	DebugLogCommand string `json:"debugLogCommand"`
}

type shell struct {
	id, name    string
	executables []string
	powerShell  bool
}

func shells() []shell {
	list := []shell{{id: "zsh", name: "zsh", executables: []string{"zsh"}}, {id: "bash", name: "Bash", executables: []string{"bash"}}, {id: "pwsh", name: "PowerShell 7", executables: []string{"pwsh"}, powerShell: true}}
	if runtime.GOOS == "windows" {
		// Bash and zsh on Windows mean WSL or Git Bash, which this build cannot hook.
		return []shell{list[2], {id: "powershell", name: "Windows PowerShell", executables: []string{"powershell"}, powerShell: true}}
	}
	return list
}

func findShell(id string) (shell, error) {
	for _, candidate := range shells() {
		if candidate.id == id {
			return candidate, nil
		}
	}
	return shell{}, fmt.Errorf("unsupported shell %q", id)
}

// DefaultShell is the shell most new terminals use.
func DefaultShell() string {
	if runtime.GOOS == "windows" {
		if _, err := core.FindTool("pwsh"); err == nil {
			return "pwsh"
		}
		return "powershell"
	}
	switch name := filepath.Base(os.Getenv("SHELL")); name {
	case "zsh", "bash", "pwsh":
		return name
	}
	if runtime.GOOS == "darwin" {
		return "zsh"
	}
	return "bash"
}

func ListStatuses() ([]Status, error) {
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return nil, err
	}
	statuses := []Status{}
	for _, item := range shells() {
		statuses = append(statuses, statusFor(item, paths))
	}
	return statuses, nil
}

func statusFor(item shell, paths core.AppDataPaths) Status {
	script := item.script(paths)
	status := Status{Shell: item.id, DisplayName: item.name, Default: item.id == DefaultShell(), ProfileState: ProfileMissing}
	if item.powerShell {
		source := ". " + runtimefiles.PowerShellQuote(script)
		status.ActivateCommand, status.PauseCommand = source, "$env:PRODTAG_ENABLED = '0'"
		status.DebugCommand, status.DebugLogCommand = "$env:PRODTAG_DEBUG = '1'", "Get-Content (Join-Path ([IO.Path]::GetTempPath()) 'prodtag-debug.log') -Tail 50"
	} else {
		status.ActivateCommand, status.PauseCommand = "source "+runtimefiles.ShellQuote(script), "PRODTAG_ENABLED=0"
		status.DebugCommand, status.DebugLogCommand = "PRODTAG_DEBUG=1", `tail -n 50 "${TMPDIR:-/tmp}/prodtag-debug.log"`
	}
	executable, err := item.find()
	if err != nil {
		status.Problem = item.name + " is not installed."
		return status
	}
	status.Available = true
	profile, problem, err := item.profile(executable)
	if err != nil {
		status.Problem = err.Error()
		return status
	}
	status.ProfilePath, status.ProfileState = profile, DetectMarkerState(profile)
	switch status.ProfileState {
	case ProfileConfigured:
		if _, err := os.Stat(script); err != nil || !runtimefiles.Installed(paths) {
			status.Problem = "ProdTag's background files are missing. Reconnect to restore them."
		} else {
			status.Connected, status.Problem = true, problem
		}
	case ProfilePartial:
		status.Problem = errPartialBlock.Error()
	case ProfileUnreadable:
		status.Problem = "ProdTag cannot read " + profile + "."
	}
	return status
}

// Connect installs the runtime files and adds ProdTag to the shell's profile.
func Connect(id string) error {
	item, err := findShell(id)
	if err != nil {
		return err
	}
	executable, err := item.find()
	if err != nil {
		return fmt.Errorf("%s is not installed", item.name)
	}
	profile, _, err := item.profile(executable)
	if err != nil {
		return err
	}
	paths, err := core.GetAppDataPaths()
	if err != nil {
		return err
	}
	// The hook does nothing until the filter exists, so make sure it does.
	if _, err := core.LoadConfigSnapshot(); err != nil {
		return err
	}
	if !runtimefiles.Installed(paths) || runtimefiles.Outdated(paths) || !exists(item.script(paths)) {
		if err := runtimefiles.Install(paths); err != nil {
			return err
		}
	}
	return InstallMarkedBlock(profile, item.block(paths))
}

// Disconnect removes ProdTag from the shell's profile. Terminals that are
// already open keep working until they close, so the script stays in place.
func Disconnect(id string) error {
	item, err := findShell(id)
	if err != nil {
		return err
	}
	executable, err := item.find()
	if err != nil {
		return nil
	}
	profile, _, err := item.profile(executable)
	if err != nil {
		return err
	}
	return RemoveMarkedBlock(profile)
}

// DisconnectAll removes ProdTag from every shell profile.
func DisconnectAll() error {
	for _, item := range shells() {
		if err := Disconnect(item.id); err != nil {
			return fmt.Errorf("%s: %w", item.name, err)
		}
	}
	return nil
}

func (item shell) find() (string, error) {
	for _, name := range item.executables {
		if path, err := core.FindTool(name); err == nil {
			return path, nil
		}
	}
	return "", exec.ErrNotFound
}

func (item shell) script(paths core.AppDataPaths) string {
	switch {
	case item.powerShell:
		return paths.PowerShellScript
	case item.id == "bash":
		return paths.BashScript
	}
	return paths.ZshScript
}

// block is what goes between the markers. It stays quiet if ProdTag's files
// are ever removed, so a leftover block can never break a terminal.
func (item shell) block(paths core.AppDataPaths) string {
	var body string
	switch script := item.script(paths); {
	case item.powerShell:
		quoted := runtimefiles.PowerShellQuote(script)
		body = "if (Test-Path -LiteralPath " + quoted + ") { . " + quoted + " }"
	case item.id == "bash":
		quoted := runtimefiles.ShellQuote(script)
		body = `if [ -n "$BASH_VERSION" ] && [ -r ` + quoted + " ]; then . " + quoted + "; fi"
	default:
		quoted := runtimefiles.ShellQuote(script)
		body = "if [ -r " + quoted + " ]; then source " + quoted + "; fi"
	}
	return MarkerStart + "\n" + body + "\n" + MarkerEnd
}

// profile returns the startup file to edit and any problem that would stop it
// from running.
func (item shell) profile(executable string) (string, string, error) {
	if item.powerShell {
		return powerShellProfile(executable)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	if item.id == "zsh" {
		return filepath.Join(zshConfigDir(executable, home), ".zshrc"), "", nil
	}
	if runtime.GOOS != "darwin" {
		return filepath.Join(home, ".bashrc"), "", nil
	}
	// macOS terminals start login shells, which read only the first of these
	// that exists. Creating a new .bash_profile would hide the user's .profile.
	for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
		if path := filepath.Join(home, name); exists(path) {
			return path, "", nil
		}
	}
	return filepath.Join(home, ".bash_profile"), "", nil
}

// zshConfigDir honours ZDOTDIR, which is normally set in .zshenv and therefore
// invisible to an app started from the Dock.
func zshConfigDir(executable, home string) string {
	if dir := os.Getenv("ZDOTDIR"); dir != "" {
		return dir
	}
	if !exists(filepath.Join(home, ".zshenv")) {
		return home
	}
	output, err := exec.Command(executable, "-c", `print -rn -- "${ZDOTDIR:-$HOME}"`).Output()
	if dir := strings.TrimSpace(string(output)); err == nil && filepath.IsAbs(dir) {
		return dir
	}
	return home
}

type powerShellInfo struct {
	profile, problem string
	err              error
}

// Asking PowerShell takes a noticeable moment, so each answer is kept.
var powerShellCache sync.Map

func powerShellProfile(executable string) (string, string, error) {
	if cached, ok := powerShellCache.Load(executable); ok {
		info := cached.(powerShellInfo)
		return info.profile, info.problem, info.err
	}
	info := powerShellInfo{}
	cmd := exec.Command(executable, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "$PROFILE.CurrentUserAllHosts; (Get-ExecutionPolicy).ToString()")
	core.HideWindow(cmd)
	output, err := cmd.Output()
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(output), "\r\n", "\n")), "\n")
	if info.profile = strings.TrimSpace(lines[0]); err != nil || info.profile == "" {
		info.err = fmt.Errorf("could not find the PowerShell profile location")
	}
	if policy := strings.TrimSpace(lines[len(lines)-1]); runtime.GOOS == "windows" && (policy == "Restricted" || policy == "AllSigned") {
		info.problem = "PowerShell is set to block profile scripts. Run: Set-ExecutionPolicy -Scope CurrentUser RemoteSigned"
	}
	powerShellCache.Store(executable, info)
	return info.profile, info.problem, info.err
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }
