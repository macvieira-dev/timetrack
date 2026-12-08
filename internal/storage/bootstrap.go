// internal/storage/bootstrap.go
package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// EnsureDataFiles garante que data/daily-summary.json e data/sessions.jsonl
// existam (vazios) num install limpo, para que distribuir só o .exe +
// config.json seja suficiente — sem depender do primeiro Tick/Pause para
// criá-los. Nunca sobrescreve um arquivo existente.
//
// current.json e window-state.json ficam de fora de propósito: a ausência
// deles já é o estado válido "nenhuma tarefa ativa" / "sem posição salva
// ainda" (LoadCurrent/LoadWindowState tratam isso como nil, não erro).
// Pré-criar window-state.json com zeros, em especial, forçaria a janela a
// abrir em (0,0) com tamanho 0 no primeiro launch.
func EnsureDataFiles(dataDir string) error {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return fmt.Errorf("storage: ensure data dir %s: %w", dataDir, err)
	}

	dailyPath := filepath.Join(dataDir, "daily-summary.json")
	if err := ensureFileExists(dailyPath, []byte("{}")); err != nil {
		return err
	}

	sessionsPath := filepath.Join(dataDir, "sessions.jsonl")
	if err := ensureFileExists(sessionsPath, []byte{}); err != nil {
		return err
	}

	return nil
}

func ensureFileExists(path string, defaultContent []byte) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage: stat %s: %w", path, err)
	}
	if err := os.WriteFile(path, defaultContent, 0644); err != nil {
		return fmt.Errorf("storage: create %s: %w", path, err)
	}
	return nil
}
