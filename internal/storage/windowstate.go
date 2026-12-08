package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type WindowState struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

func LoadWindowState(path string) (*WindowState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("storage: read window state %s: %w", path, err)
	}
	var w WindowState
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("storage: parse window state %s: %w", path, err)
	}
	return &w, nil
}

func SaveWindowState(path string, w WindowState) error {
	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return fmt.Errorf("storage: marshal window state: %w", err)
	}
	if err := ensureDir(path); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("storage: write window state %s: %w", path, err)
	}
	return nil
}
