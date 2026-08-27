package main

import (
	"ProdTag/internal/core"
	"errors"
	"fmt"
	"strings"
	"time"
)

type PlaylistRequest struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	SoundIDs             []string `json:"soundIds"`
	ShuffleEnabled       bool     `json:"shuffleEnabled"`
	AvoidImmediateRepeat bool     `json:"avoidImmediateRepeat"`
}

func (a *App) CreatePlaylist(request PlaylistRequest) (ConfigSnapshot, error) {
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	playlist, err := playlistFromRequest(request, snapshot.Config.Sounds)
	if err != nil {
		return ConfigSnapshot{}, err
	}
	playlist.ID, err = newSoundID()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	playlist.CreatedAt = now
	playlist.UpdatedAt = now
	snapshot.Config.Playlists = append(snapshot.Config.Playlists, playlist)
	return a.SaveConfig(snapshot.Config)
}
func (a *App) UpdatePlaylist(request PlaylistRequest) (ConfigSnapshot, error) {
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	index := findPlaylistIndex(snapshot.Config.Playlists, request.ID)
	if index < 0 {
		return ConfigSnapshot{}, fmt.Errorf("playlist %s not found", request.ID)
	}
	playlist, err := playlistFromRequest(request, snapshot.Config.Sounds)
	if err != nil {
		return ConfigSnapshot{}, err
	}
	playlist.ID = request.ID
	playlist.CreatedAt = snapshot.Config.Playlists[index].CreatedAt
	playlist.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	snapshot.Config.Playlists[index] = playlist
	return a.SaveConfig(snapshot.Config)
}
func (a *App) DeletePlaylist(id string) (ConfigSnapshot, error) {
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	index := findPlaylistIndex(snapshot.Config.Playlists, id)
	if index < 0 {
		return ConfigSnapshot{}, fmt.Errorf("playlist %s not found", id)
	}
	snapshot.Config.Playlists = append(snapshot.Config.Playlists[:index], snapshot.Config.Playlists[index+1:]...)
	_ = core.ClearPlaylistRuntimeState(id)
	return a.SaveConfig(snapshot.Config)
}
func (a *App) AddSoundsToPlaylist(id string, soundIDs []string) (ConfigSnapshot, error) {
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		return ConfigSnapshot{}, err
	}
	index := findPlaylistIndex(snapshot.Config.Playlists, id)
	if index < 0 {
		return ConfigSnapshot{}, fmt.Errorf("playlist %s not found", id)
	}
	existing := map[string]bool{}
	for _, soundID := range snapshot.Config.Playlists[index].SoundIDs {
		existing[soundID] = true
	}
	for _, soundID := range soundIDs {
		if findSoundIndex(snapshot.Config.Sounds, soundID) < 0 {
			return ConfigSnapshot{}, fmt.Errorf("sound %s not found", soundID)
		}
		if !existing[soundID] {
			snapshot.Config.Playlists[index].SoundIDs = append(snapshot.Config.Playlists[index].SoundIDs, soundID)
			existing[soundID] = true
		}
	}
	snapshot.Config.Playlists[index].UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	return a.SaveConfig(snapshot.Config)
}
func playlistFromRequest(request PlaylistRequest, sounds []SoundRecord) (PlaylistRecord, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" {
		return PlaylistRecord{}, errors.New("playlist name cannot be empty")
	}
	seen := map[string]bool{}
	ids := []string{}
	for _, id := range request.SoundIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if findSoundIndex(sounds, id) < 0 {
			return PlaylistRecord{}, fmt.Errorf("sound %s not found", id)
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return PlaylistRecord{Name: name, SoundIDs: ids, ShuffleEnabled: request.ShuffleEnabled, AvoidImmediateRepeat: request.AvoidImmediateRepeat}, nil
}
func findPlaylistIndex(playlists []PlaylistRecord, id string) int {
	for i := range playlists {
		if playlists[i].ID == id {
			return i
		}
	}
	return -1
}

func (a *App) GetPlaylistPreviewDataURL(id string) (string, error) {
	snapshot, err := LoadConfigSnapshot()
	if err != nil {
		return "", err
	}
	sound, message := core.ResolveRuleTargetRuntime(snapshot.Config, RuleRecord{TargetType: "playlist", TargetID: id})
	if sound == nil {
		return "", errors.New(message)
	}
	return a.GetSoundPreviewDataURL(sound.ID)
}
