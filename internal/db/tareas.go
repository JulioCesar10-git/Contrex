package db

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrTarea   = errors.New("Escribe que hay que hacer")
	ErrFecha   = errors.New("Fecha no valida usa: (AAAA-MM-DD)")
	ErrNoTarea = errors.New("Tarea no encontrada")
)

// Es un pendiente o recordatorio del dashboard
type Tarea struct {
	ID    int64
	Texto string
	Fecha string
	Hecha bool
}

// Guarda una tarea nueva
func (s *Store) CrearTarea(t *Tarea) error {
	t.Texto = strings.TrimSpace(t.Texto)
	if t.Texto == "" {
		return ErrTarea
	}
	if _, err := time.Parse("2006-01-02", t.Fecha); err != nil {
		return ErrFecha
	}

	res, err := s.conn.Exec(`INSERT INTO tareas (texto, fecha) VALUES (?, ?)`, t.Texto, t.Fecha)
	if err != nil {
		return err
	}
	t.ID, err = res.LastInsertId()
	return err
}

// Tareas regresa todas: primero las pendientes, cada grupo por fecha
func (s *Store) Tareas() ([]Tarea, error) {
	filas, err := s.conn.Query(`
		SELECT id, texto, fecha, hecha FROM tareas
		ORDER BY hecha, fecha, id`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var ts []Tarea
	for filas.Next() {
		var t Tarea
		if err := filas.Scan(&t.ID, &t.Texto, &t.Fecha, &t.Hecha); err != nil {
			return nil, err
		}
		ts = append(ts, t)
	}
	return ts, filas.Err()
}

// Pone como hecha o pendiente la terea
func (s *Store) MarcarTarea(id int64, hecha bool) error {
	res, err := s.conn.Exec(`UPDATE tareas SET hecha = ? WHERE id = ?`, hecha, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoTarea
	}
	return nil
}

// Elimina la tarea
func (s *Store) BorrarTarea(id int64) error {
	res, err := s.conn.Exec(`DELETE FROM tareas WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoTarea
	}
	return nil
}
