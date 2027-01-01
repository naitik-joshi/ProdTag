package agent

import (
	"ProdTag/internal/core"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// openDesktopApp starts the app from the location it recorded when it last
// ran. A second launch just focuses the existing window.
func openDesktopApp(paths core.AppDataPaths) error {
	data, err := os.ReadFile(paths.AppLocationFile)
	if err != nil {
		return err
	}
	location := strings.TrimSpace(string(data))
	if location == "" {
		return errors.New("the ProdTag app location is unknown")
	}
	cmd := exec.Command(location)
	if runtime.GOOS == "darwin" && strings.HasSuffix(location, ".app") {
		cmd = exec.Command("/usr/bin/open", location)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
