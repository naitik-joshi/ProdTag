package core

import (
	"encoding/json"
	"errors"
	"os"
)

type RuntimeState struct {
	PlaylistLastSound map[string]string `json:"playlistLastSound"`
}

func readRuntimeState(path string) RuntimeState {
	state := RuntimeState{PlaylistLastSound: map[string]string{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return state
	}
	if json.Unmarshal(data, &state) != nil || state.PlaylistLastSound == nil {
		state.PlaylistLastSound = map[string]string{}
	}
	return state
}

func ClearPlaylistRuntimeState(playlistID string) error {
	paths, err := GetAppDataPaths()
	if err != nil {
		return err
	}
	return withFileLock(paths.RuntimeStateFile+".lock", func() error {
		state := readRuntimeState(paths.RuntimeStateFile)
		delete(state.PlaylistLastSound, playlistID)
		if len(state.PlaylistLastSound) == 0 {
			if err := os.Remove(paths.RuntimeStateFile); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return nil
		}
		return WriteJSON(paths.RuntimeStateFile, state)
	})
}
