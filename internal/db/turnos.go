package db

import (
	"database/sql"
	"errors"
	"strings"
)

var (
	ErrYaAbierta = errors.New("la caja ya se abrió hoy")
	ErrMovMonto  = errors.New("el monto debe ser mayor a cero")
	ErrMovMotivo = errors.New("escribe el motivo (ej. pago al repartidor del gas)")
	ErrMovTipo   = errors.New("el tipo debe ser entrada o salida")
)

type Apertura struct {
	ID        int64
	UsuarioID int64
	Fecha     string
	Hora      string
	Fondo     int64
}

type MovCaja struct {
	ID        int64
	UsuarioID int64
	Fecha     string
	Tipo      string
	Monto     int64
	Motivo    string
}

func (s *Store) AperturaDe(usuarioID int64, dia string) (*Apertura, error) {
	a := Apertura{UsuarioID: usuarioID, Fecha: dia}
	err := s.conn.QueryRow(`SELECT id, hora, fondo FROM aperturas WHERE usuario_id = ? AND fecha = ?`,
		usuarioID, dia).Scan(&a.ID, &a.Hora, &a.Fondo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) AbrirCaja(a *Apertura) error {
	if a.Fondo < 0 {
		return errors.New("el fondo no puede ser negativo")
	}
	res, err := s.conn.Exec(`INSERT INTO aperturas (usuario_id, fecha, hora, fondo) VALUES (?, ?, ?, ?)`,
		a.UsuarioID, a.Fecha, a.Hora, a.Fondo)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrYaAbierta
		}
		return err
	}
	a.ID, err = res.LastInsertId()
	return err
}

func (s *Store) GuardarMovCaja(m *MovCaja) error {
	m.Motivo = strings.TrimSpace(m.Motivo)
	switch {
	case m.Tipo != "entrada" && m.Tipo != "salida":
		return ErrMovTipo
	case m.Monto <= 0:
		return ErrMovMonto
	case m.Motivo == "":
		return ErrMovMotivo
	}
	res, err := s.conn.Exec(`INSERT INTO movs_caja (usuario_id, fecha, tipo, monto, motivo) VALUES (?, ?, ?, ?, ?)`,
		m.UsuarioID, m.Fecha, m.Tipo, m.Monto, m.Motivo)
	if err != nil {
		return err
	}
	m.ID, err = res.LastInsertId()
	return err
}

func (s *Store) MovsCaja(usuarioID int64, dia string) ([]MovCaja, error) {
	filas, err := s.conn.Query(`
		SELECT id, fecha, tipo, monto, motivo FROM movs_caja
		WHERE usuario_id = ? AND substr(fecha, 1, 10) = ?
		ORDER BY fecha, id`, usuarioID, dia)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var out []MovCaja
	for filas.Next() {
		m := MovCaja{UsuarioID: usuarioID}
		if err := filas.Scan(&m.ID, &m.Fecha, &m.Tipo, &m.Monto, &m.Motivo); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, filas.Err()
}
