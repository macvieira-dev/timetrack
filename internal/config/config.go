// internal/config/config.go
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Config struct {
	Tasks []Task `json:"tasks"`
}

var DefaultConfig = Config{
	Tasks: []Task{
		{ID: "erp", Name: "ERP Financeiro", Color: "#2563EB"},
		{ID: "crm", Name: "CRM", Color: "#16A34A"},
		{ID: "hermes", Name: "IA Hermes", Color: "#9333EA"},
		{ID: "meet", Name: "Reuniões", Color: "#EA580C"},
		{ID: "support", Name: "Suporte", Color: "#DC2626"},
	},
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}
	return &cfg, nil
}

func EnsureDefault(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	data, err := json.MarshalIndent(DefaultConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("config: marshal default: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("config: write default %s: %w", path, err)
	}
	return nil
}
