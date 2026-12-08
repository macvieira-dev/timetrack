// internal/storage/sessions.go
package storage

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type SessionRecord struct {
	TaskID  string `json:"taskId"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Seconds int64  `json:"seconds"`
}

func AppendSession(path string, s SessionRecord) error {
	if err := ensureDir(path); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("storage: open sessions %s: %w", path, err)
	}
	defer f.Close()

	data, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("storage: marshal session: %w", err)
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("storage: append session %s: %w", path, err)
	}
	return nil
}

func LoadSessions(path string) ([]SessionRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []SessionRecord{}, nil
		}
		return nil, fmt.Errorf("storage: open sessions %s: %w", path, err)
	}
	defer f.Close()

	sessions := []SessionRecord{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var s SessionRecord
		if err := json.Unmarshal([]byte(line), &s); err != nil {
			return nil, fmt.Errorf("storage: parse session line %q: %w", line, err)
		}
		sessions = append(sessions, s)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("storage: scan sessions %s: %w", path, err)
	}
	return sessions, nil
}
