package db

import (
	"database/sql"
	_ "embed" // Permite meter archivos --schema.sql-- dentro del ejecutable
	"fmt"

	_ "modernc.org/sqlite" // Driver de SQLite
)

//go:embed schema.sql
var esquema string

// Para guardar la conexion a la BD
type Store struct {
	conn *sql.DB
}

// Abre el archivo de la base de datos
func Abrir(ruta string) (*Store, error) {
	conn, err := sql.Open("sqlite", ruta)
	if err != nil {
		return nil, fmt.Errorf("No se pudo abrir la base de datos: %w", err)
	}

	// Una sola conexion a la vez en la app de escritorio
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		conn.Close()
		return nil, fmt.Errorf("No se pudieron activar las claves foraneas: %w", err)
	}

	if _, err := conn.Exec(esquema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("No se pudieron crear las tablas: %w", err)
	}

	return &Store{conn: conn}, nil
}

// Cerrar la conexion
func (s *Store) Cerrar() error {
	return s.conn.Close()
}
