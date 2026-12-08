// internal/storage/fs.go
package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// ensureDir garante que o diretório pai de path exista, criando-o (e
// quaisquer diretórios intermediários) se necessário. Chamado por toda
// função que grava em disco, já que um install limpo (só o .exe +
// config.json) não tem `data/` até a primeira escrita.
func ensureDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("storage: ensure dir %s: %w", dir, err)
	}
	return nil
}
