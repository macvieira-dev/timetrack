// internal/storage/current.go
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const TimeLayout = "2006-01-02T15:04:05"

type CurrentState struct {
	TaskID     string `json:"taskId"`
	StartTime  string `json:"startTime"`
	LastUpdate string `json:"lastUpdate"`
	Status     string `json:"status"`
}

func LoadCurrent(path string) (*CurrentState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("storage: read current %s: %w", path, err)
	}
	var s CurrentState
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("storage: parse current %s: %w", path, err)
	}
	return &s, nil
}

func SaveCurrent(path string, s *CurrentState) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("storage: marshal current: %w", err)
	}
	if err := ensureDir(path); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("storage: write current %s: %w", path, err)
	}
	return nil
}
