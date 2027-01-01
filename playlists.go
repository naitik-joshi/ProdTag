package main

import (
	"ProdTag/internal/core"
	"errors"
	"strings"
)

type PlaylistRequest struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	SoundIDs             []string `json:"soundIds"`
	ShuffleEnabled       bool     `json:"shuffleEnabled"`
	AvoidImmediateRepeat bool     `json:"avoidImmediateRepeat"`
}

// SavePlaylist creates a playlist, or updates the one with the given ID.
func (a *App) SavePlaylist(request PlaylistRequest) (core.ConfigSnapshot, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" {
		return core.ConfigSnapshot{}, errors.New("give the playlist a name")
	}
	return core.UpdateConfig(func(config *core.AppConfig) error {
		soundIDs, err := uniqueSounds(*config, request.SoundIDs)
		if err != nil {
			return err
		}
		playlist := core.PlaylistRecord{ID: request.ID, Name: name, SoundIDs: soundIDs, ShuffleEnabled: request.ShuffleEnabled, AvoidImmediateRepeat: request.AvoidImmediateRepeat, CreatedAt: timestamp(), UpdatedAt: timestamp()}
		if request.ID == "" {
			if playlist.ID, err = newID(); err != nil {
				return err
			}
			config.Playlists = append(config.Playlists, playlist)
			return nil
		}
		index, err := findPlaylist(*config, request.ID)
		if err != nil {
			return err
		}
		playlist.CreatedAt = config.Playlists[index].CreatedAt
		config.Playlists[index] = playlist
		return nil
	})
}

func (a *App) DeletePlaylist(id string) (core.ConfigSnapshot, error) {
	return core.UpdateConfig(func(config *core.AppConfig) error {
		index, err := findPlaylist(*config, id)
		if err != nil {
			return err
		}
		config.Playlists = append(config.Playlists[:index], config.Playlists[index+1:]...)
		return nil
	})
}

func (a *App) AddSoundsToPlaylist(id string, soundIDs []string) (core.ConfigSnapshot, error) {
	return core.UpdateConfig(func(config *core.AppConfig) error {
		index, err := findPlaylist(*config, id)
		if err != nil {
			return err
		}
		playlist := &config.Playlists[index]
		combined, err := uniqueSounds(*config, append(append([]string{}, playlist.SoundIDs...), soundIDs...))
		if err != nil {
			return err
		}
		playlist.SoundIDs, playlist.UpdatedAt = combined, timestamp()
		return nil
	})
}

func uniqueSounds(config core.AppConfig, ids []string) ([]string, error) {
	seen := map[string]bool{}
	unique := []string{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		if _, err := findSound(config, id); err != nil {
			return nil, err
		}
		seen[id] = true
		unique = append(unique, id)
	}
	return unique, nil
}

func findPlaylist(config core.AppConfig, id string) (int, error) {
	for i := range config.Playlists {
		if config.Playlists[i].ID == id {
			return i, nil
		}
	}
	return -1, errors.New("that playlist no longer exists")
}
