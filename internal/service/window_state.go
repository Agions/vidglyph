package service

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// WindowState stores persisted desktop window dimensions and position.
type WindowState struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	X      int `json:"x"`
	Y      int `json:"y"`
	HasPos bool `json:"hasPos"`
}

const (
	defaultWindowWidth  = 1400
	defaultWindowHeight = 900
	minWindowWidth      = 760
	minWindowHeight     = 600
	maxWindowWidth      = 5120
	maxWindowHeight     = 2880
)

func windowStatePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", err
	}
	return filepath.Join(home, ".vidglyph", "window_state.json"), nil
}

// LoadWindowState reads the persisted window bounds with safe defaults and clamping.
func LoadWindowState() WindowState {
	fallback := WindowState{
		Width:  defaultWindowWidth,
		Height: defaultWindowHeight,
	}
	path, err := windowStatePath()
	if err != nil {
		return fallback
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}
	var st WindowState
	if err := json.Unmarshal(data, &st); err != nil {
		return fallback
	}
	if st.Width < minWindowWidth {
		st.Width = minWindowWidth
	} else if st.Width > maxWindowWidth {
		st.Width = defaultWindowWidth
	}
	if st.Height < minWindowHeight {
		st.Height = minWindowHeight
	} else if st.Height > maxWindowHeight {
		st.Height = defaultWindowHeight
	}
	return st
}

// SaveWindowState writes the current window bounds to ~/.vidglyph/window_state.json.
func SaveWindowState(st WindowState) error {
	if st.Width < minWindowWidth || st.Height < minWindowHeight {
		return nil
	}
	path, err := windowStatePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
