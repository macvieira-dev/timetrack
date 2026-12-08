// internal/storage/daily.go
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type DailySummary map[string]map[string]int64

func LoadDailySummary(path string) (DailySummary, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DailySummary{}, nil
		}
		return nil, fmt.Errorf("storage: read daily summary %s: %w", path, err)
	}
	d := DailySummary{}
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("storage: parse daily summary %s: %w", path, err)
	}
	return d, nil
}

func SaveDailySummary(path string, d DailySummary) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return fmt.Errorf("storage: marshal daily summary: %w", err)
	}
	if err := ensureDir(path); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("storage: write daily summary %s: %w", path, err)
	}
	return nil
}

func (d DailySummary) AddSeconds(date, taskID string, seconds int64) {
	if d[date] == nil {
		d[date] = map[string]int64{}
	}
	d[date][taskID] += seconds
}
