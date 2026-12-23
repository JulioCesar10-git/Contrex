package db

import (
	"database/sql"
	"errors"
)

// CorteDe regresa el corte de un cajero en un día, o nil si todavia no hay
func (s *Store) CorteDe(usuarioID int64, dia string) (*Corte, error) {
	c := Corte{UsuarioID: usuarioID, Fecha: dia}
	err := s.conn.QueryRow(`
		SELECT c.id, u.nombre, c.fondo, c.efectivo, c.tarjeta, c.entradas, c.salidas, c.tickets,
		       c.contado, c.diferencia, c.notas, c.hecho_por, c.creado_en
		FROM cortes c
		JOIN usuarios u ON u.id = c.usuario_id
		WHERE c.usuario_id = ? AND c.fecha = ?`, usuarioID, dia).
		Scan(&c.ID, &c.Cajero, &c.Fondo, &c.Efectivo, &c.Tarjeta, &c.Entradas, &c.Salidas, &c.Tickets,
			&c.Contado, &c.Diferencia, &c.Notas, &c.HechoPor, &c.Creado)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}
