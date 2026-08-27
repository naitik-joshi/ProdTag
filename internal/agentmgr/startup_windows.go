//go:build windows

package agentmgr

import (
	"ProdTag/internal/core"
	"errors"
	"golang.org/x/sys/windows/registry"
)

const runRegistryPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func setLaunchAtLogin(paths core.AppDataPaths, enabled bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runRegistryPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		err = k.DeleteValue("ProdTag Agent")
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	return k.SetStringValue("ProdTag Agent", WindowsRunValue(paths.AgentBinary))
}
func LaunchAtLoginStatus(core.AppDataPaths) (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runRegistryPath, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()
	_, _, err = k.GetStringValue("ProdTag Agent")
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
