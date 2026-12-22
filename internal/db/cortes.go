package db

import (
	"errors"
	"strings"
)

var ErrCorteExiste = errors.New("ese cajero ya tiene corte de caja en ese día")

// Movimientos es lo que vendió un cajero en un día
type Movimientos struct {
	Tickets    int64
	Efectivo   int64
	Tarjeta    int64
	Cancelados int64
	Entradas   int64
	Salidas    int64
}

// Corte es un corte de caja guardado
type Corte struct {
	ID         int64
	UsuarioID  int64
	Cajero     string
	Fecha      string
	Fondo      int64
	Efectivo   int64
	Tarjeta    int64
	Entradas   int64
	Salidas    int64
	Tickets    int64
	Contado    int64
	Diferencia int64
	Notas      string
	HechoPor   int64
	Creado     string
}

func (s *Store) MovimientosDia(usuarioID int64, dia string) (Movimientos, error) {
	var m Movimientos
	err := s.conn.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN cancelada = 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN cancelada = 0 AND metodo_pago = 'efectivo' THEN total_centavos ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN cancelada = 0 AND metodo_pago = 'tarjeta'  THEN total_centavos ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN cancelada = 1 THEN 1 ELSE 0 END), 0)
		FROM ventas
		WHERE usuario_id = ? AND substr(fecha, 1, 10) = ?`, usuarioID, dia).
		Scan(&m.Tickets, &m.Efectivo, &m.Tarjeta, &m.Cancelados)
	if err != nil {
		return m, err
	}
	err = s.conn.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN tipo = 'entrada' THEN monto ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN tipo = 'salida'  THEN monto ELSE 0 END), 0)
		FROM movs_caja
		WHERE usuario_id = ? AND substr(fecha, 1, 10) = ?`, usuarioID, dia).
		Scan(&m.Entradas, &m.Salidas)
	return m, err
}

func (m Movimientos) Esperado(fondo int64) int64 {
	return fondo + m.Efectivo + m.Entradas - m.Salidas
}

func (s *Store) GuardarCorte(c *Corte) error {
	if c.Fondo < 0 || c.Contado < 0 {
		return errors.New("el fondo y el efectivo contado no pueden ser negativos")
	}
	ap, err := s.AperturaDe(c.UsuarioID, c.Fecha)
	if err != nil {
		return err
	}
	if ap != nil {
		c.Fondo = ap.Fondo
	}
	m, err := s.MovimientosDia(c.UsuarioID, c.Fecha)
	if err != nil {
		return err
	}
	c.Efectivo, c.Tarjeta, c.Tickets = m.Efectivo, m.Tarjeta, m.Tickets
	c.Entradas, c.Salidas = m.Entradas, m.Salidas
	c.Diferencia = c.Contado - m.Esperado(c.Fondo)
	c.Notas = strings.TrimSpace(c.Notas)

	res, err := s.conn.Exec(`
		INSERT INTO cortes (usuario_id, fecha, fondo, efectivo, tarjeta, entradas, salidas, tickets, contado, diferencia, notas, hecho_por)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.UsuarioID, c.Fecha, c.Fondo, c.Efectivo, c.Tarjeta, c.Entradas, c.Salidas, c.Tickets, c.Contado, c.Diferencia, c.Notas, c.HechoPor)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrCorteExiste
		}
		return err
	}
	c.ID, err = res.LastInsertId()
	return err
}

func (s *Store) Cortes(limite int) ([]Corte, error) {
	filas, err := s.conn.Query(`
		SELECT c.id, c.usuario_id, u.nombre, c.fecha, c.fondo, c.efectivo, c.tarjeta, c.entradas, c.salidas, c.tickets,
		       c.contado, c.diferencia, c.notas, c.hecho_por, c.creado_en
		FROM cortes c
		JOIN usuarios u ON u.id = c.usuario_id
		ORDER BY c.fecha DESC, c.id DESC
		LIMIT ?`, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var out []Corte
	for filas.Next() {
		var c Corte
		if err := filas.Scan(&c.ID, &c.UsuarioID, &c.Cajero, &c.Fecha, &c.Fondo, &c.Efectivo, &c.Tarjeta,
			&c.Entradas, &c.Salidas, &c.Tickets, &c.Contado, &c.Diferencia, &c.Notas, &c.HechoPor, &c.Creado); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}
