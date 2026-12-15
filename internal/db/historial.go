package db

import (
	"database/sql"
	"errors"
)

// Consultas para la seccion de Ventas reportes por mes, tickets de un periodo, productos vendidos y cancelación de ventas

var ErrYaCancelada = errors.New("esa venta ya estaba cancelada")

// Mes es un renglon de la lista de reportes
type Mes struct {
	Mes      string // "AAAA-MM"
	Ultima   string // fecha de la ultima venta del mes
	Tickets  int64
	Piezas   int64
	Total    int64
	Ganancia int64
}

// TicketRes es un renglon de la lista de tickets
type TicketRes struct {
	ID        int64
	Fecha     string // "AAAA-MM-DD HH:MM:SS"
	Cajero    string
	Metodo    string
	Piezas    int64
	Total     int64
	Cancelada bool
}

// ProdVendido es un producto con lo que se vendió de el en el periodo
type ProdVendido struct {
	ID        int64
	Nombre    string
	Categoria string
	Piezas    int64
	Total     int64
	Ganancia  int64
}

// Linea es un renglón de un ticket, ya con el nombre del producto
type Linea struct {
	Nombre   string
	Cant     int64
	Precio   int64
	Subtotal int64
}

// Meses regresa un resumen por cada mes que tenga ventas, del mas nuevo al má¿as viejo.¿
func (s *Store) Meses() ([]Mes, error) {
	filas, err := s.conn.Query(`
		SELECT substr(v.fecha, 1, 7) AS mes,
		       MAX(v.fecha),
		       COUNT(DISTINCT v.id),
		       SUM(d.cantidad),
		       SUM(d.subtotal_centavos),
		       SUM(d.subtotal_centavos - d.cantidad * p.costo_centavos)` + unir + `
		WHERE v.cancelada = 0
		GROUP BY mes
		ORDER BY mes DESC`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var ms []Mes
	for filas.Next() {
		var m Mes
		if err := filas.Scan(&m.Mes, &m.Ultima, &m.Tickets, &m.Piezas, &m.Total, &m.Ganancia); err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, filas.Err()
}

// La consulta base de un ticket
const selTicket = `
	SELECT v.id, v.fecha, u.nombre, v.metodo_pago,
	       (SELECT COALESCE(SUM(cantidad), 0) FROM detalle_venta WHERE venta_id = v.id),
	       v.total_centavos, v.cancelada
	FROM ventas v
	JOIN usuarios u ON u.id = v.usuario_id`

func escanearTicket(e escaner) (TicketRes, error) {
	var t TicketRes
	err := e.Scan(&t.ID, &t.Fecha, &t.Cajero, &t.Metodo, &t.Piezas, &t.Total, &t.Cancelada)
	return t, err
}

// Tickets regresa las ventas de un periodo
func (s *Store) Tickets(desde, hasta string) ([]TicketRes, error) {
	filas, err := s.conn.Query(selTicket+`
		WHERE substr(v.fecha, 1, 10) BETWEEN ? AND ?
		ORDER BY v.fecha DESC, v.id DESC`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var ts []TicketRes
	for filas.Next() {
		t, err := escanearTicket(filas)
		if err != nil {
			return nil, err
		}
		ts = append(ts, t)
	}
	return ts, filas.Err()
}

// TicketPorID regresa un solo ticket
func (s *Store) TicketPorID(id int64) (TicketRes, error) {
	t, err := escanearTicket(s.conn.QueryRow(selTicket+` WHERE v.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNoVenta
	}
	return t, err
}

// Vendidos regresa cada producto vendido en el periodo, del que más piezas tuvo al que menos
func (s *Store) Vendidos(desde, hasta string) ([]ProdVendido, error) {
	filas, err := s.conn.Query(`
		SELECT p.id, p.nombre, p.categoria,
		       SUM(d.cantidad) AS piezas,
		       SUM(d.subtotal_centavos),
		       SUM(d.subtotal_centavos - d.cantidad * p.costo_centavos)`+unir+`
		WHERE v.cancelada = 0 AND substr(v.fecha, 1, 10) BETWEEN ? AND ?
		GROUP BY p.id
		ORDER BY piezas DESC, p.nombre`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var ps []ProdVendido
	for filas.Next() {
		var p ProdVendido
		if err := filas.Scan(&p.ID, &p.Nombre, &p.Categoria, &p.Piezas, &p.Total, &p.Ganancia); err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	return ps, filas.Err()
}

// Lineas regresa los renglones de un ticket con el nombre de cada producto
func (s *Store) Lineas(ventaID int64) ([]Linea, error) {
	filas, err := s.conn.Query(`
		SELECT p.nombre, d.cantidad, d.precio_unitario_centavos, d.subtotal_centavos
		FROM detalle_venta d
		JOIN productos p ON p.id = d.producto_id
		WHERE d.venta_id = ?
		ORDER BY d.id`, ventaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var ls []Linea
	for filas.Next() {
		var l Linea
		if err := filas.Scan(&l.Nombre, &l.Cant, &l.Precio, &l.Subtotal); err != nil {
			return nil, err
		}
		ls = append(ls, l)
	}
	return ls, filas.Err()
}

// CancelarVenta marca la venta como cancelada y regresa las piezas al stock
func (s *Store) CancelarVenta(id int64) error {
	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var cancelada bool
	err = tx.QueryRow(`SELECT cancelada FROM ventas WHERE id = ?`, id).Scan(&cancelada)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoVenta
	}
	if err != nil {
		return err
	}
	if cancelada {
		return ErrYaCancelada
	}

	if _, err := tx.Exec(`UPDATE ventas SET cancelada = 1 WHERE id = ?`, id); err != nil {
		return err
	}
	// Una sola consulta regresa el stock de todos los productos del ticket
	if _, err := tx.Exec(`
		UPDATE productos
		SET stock = stock + (SELECT SUM(d.cantidad) FROM detalle_venta d
		                     WHERE d.venta_id = ? AND d.producto_id = productos.id)
		WHERE id IN (SELECT producto_id FROM detalle_venta WHERE venta_id = ?)`, id, id); err != nil {
		return err
	}
	return tx.Commit()
}
