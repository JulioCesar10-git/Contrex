package db

import (
	"os"
	"path/filepath"
)

func Ruta() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "contrex")
	if err := os.MkdirAll(dir, 0o755); err != nil { // crea la carpeta si no existe
		return "", err
	}
	return filepath.Join(dir, "contrex.db"), nil
}
