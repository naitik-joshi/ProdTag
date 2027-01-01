package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// FindTool locates an external program. Apps started from Finder, the Dock or
// a login item get a minimal PATH, so the usual package manager folders are
// checked as well.
func FindTool(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err == nil {
		return path, nil
	}
	file := name
	if runtime.GOOS == "windows" && filepath.Ext(file) == "" {
		file += ".exe"
	}
	for _, dir := range toolDirs() {
		candidate := filepath.Join(dir, file)
		if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() && (runtime.GOOS == "windows" || info.Mode()&0o111 != 0) {
			return candidate, nil
		}
	}
	return "", err
}

func toolDirs() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		dirs := []string{filepath.Join(home, "scoop", "shims")}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			dirs = append(dirs, filepath.Join(local, "Microsoft", "WinGet", "Links"))
		}
		if data := os.Getenv("ProgramData"); data != "" {
			dirs = append(dirs, filepath.Join(data, "chocolatey", "bin"))
		}
		return dirs
	case "darwin":
		return []string{"/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin", filepath.Join(home, ".local", "bin")}
	}
	return []string{"/usr/local/bin", "/usr/bin", "/snap/bin", "/home/linuxbrew/.linuxbrew/bin", filepath.Join(home, ".local", "bin")}
}
