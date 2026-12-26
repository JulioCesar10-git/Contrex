package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Una devolucion regresa piezas de un ticket, vuelven al stock
var (
	ErrDevCancelada = errors.New("esa venta está cancelada: no se puede devolver")
	ErrDevVacia     = errors.New("elige al menos un producto para devolver")
	ErrDevMotivo    = errors.New("escribe el motivo de la devolución")
)

// LineaDev es un producto de un ticket, con cuantas piezas quedan por devolver
type LineaDev struct {
	ProductoID int64
	Nombre     string
	Vendida    int64
	Devuelta   int64 // en devoluciones anteriores
	Precio     int64 // precio al que se vendio
}

// Disponible es cuántas piezas todavía se pueden devolver
func (l LineaDev) Disponible() int64 { return l.Vendida - l.Devuelta }

// ItemDev es un producto que se devuelve
type ItemDev struct {
	ProductoID int64
	Cant       int64
	Precio     int64 // lo pone Devolver
	Subtotal   int64 // lo pone Devolver
}

// Devolucion es una devolucion completa
type Devolucion struct {
	ID        int64
	VentaID   int64
	UsuarioID int64
	Autorizo  int64
	Fecha     string
	Metodo    string
	Total     int64
	Motivo    string
	Items     []ItemDev
}

// consulta sirve igual con la conexión que dentro de una transaccion
type consulta interface {
	Query(q string, args ...any) (*sql.Rows, error)
}

// LineasDev regresa los productos de un ticket y cuanto queda por devolver de cada uno
func (s *Store) LineasDev(ventaID int64) ([]LineaDev, error) {
	return lineasDev(s.conn, ventaID)
}

func lineasDev(q consulta, ventaID int64) ([]LineaDev, error) {
	filas, err := q.Query(`
		SELECT d.producto_id, p.nombre, SUM(d.cantidad), MIN(d.precio_unitario_centavos),
		       COALESCE((SELECT SUM(dd.cantidad)
		                 FROM detalle_devolucion dd
		                 JOIN devoluciones dv ON dv.id = dd.devolucion_id
		                 WHERE dv.venta_id = d.venta_id AND dd.producto_id = d.producto_id), 0)
		FROM detalle_venta d
		JOIN productos p ON p.id = d.producto_id
		WHERE d.venta_id = ?
		GROUP BY d.producto_id
		ORDER BY MIN(d.id)`, ventaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var out []LineaDev
	for filas.Next() {
		var l LineaDev
		if err := filas.Scan(&l.ProductoID, &l.Nombre, &l.Vendida, &l.Precio, &l.Devuelta); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, filas.Err()
}

// Devolver guarda la devolucion
func (s *Store) Devolver(d *Devolucion, mov *MovCaja) error {
	d.Motivo = strings.TrimSpace(d.Motivo)
	if d.Motivo == "" {
		return ErrDevMotivo
	}

	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var cancelada bool
	err = tx.QueryRow(`SELECT cancelada FROM ventas WHERE id = ?`, d.VentaID).Scan(&cancelada)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoVenta
	}
	if err != nil {
		return err
	}
	if cancelada {
		return ErrDevCancelada
	}

	// Revisa cada producto contra lo que se vendio y lo ya devuelto
	ls, err := lineasDev(tx, d.VentaID)
	if err != nil {
		return err
	}
	porID := map[int64]LineaDev{}
	for _, l := range ls {
		porID[l.ProductoID] = l
	}
	d.Total = 0
	items := d.Items[:0]
	for _, it := range d.Items {
		if it.Cant == 0 {
			continue
		}
		l, ok := porID[it.ProductoID]
		if !ok {
			return fmt.Errorf("ese producto no está en el ticket #%d", d.VentaID)
		}
		if it.Cant < 0 || it.Cant > l.Disponible() {
			return fmt.Errorf("de %s solo se pueden devolver %d", l.Nombre, l.Disponible())
		}
		it.Precio, it.Subtotal = l.Precio, l.Precio*it.Cant
		d.Total += it.Subtotal
		items = append(items, it)
	}
	if len(items) == 0 {
		return ErrDevVacia
	}
	d.Items = items

	res, err := tx.Exec(`
		INSERT INTO devoluciones (venta_id, usuario_id, autorizo, fecha, metodo, total, motivo)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		d.VentaID, d.UsuarioID, d.Autorizo, d.Fecha, d.Metodo, d.Total, d.Motivo)
	if err != nil {
		return err
	}
	if d.ID, err = res.LastInsertId(); err != nil {
		return err
	}

	for _, it := range d.Items {
		if _, err := tx.Exec(`
			INSERT INTO detalle_devolucion (devolucion_id, producto_id, cantidad, precio_unitario, subtotal)
			VALUES (?, ?, ?, ?, ?)`, d.ID, it.ProductoID, it.Cant, it.Precio, it.Subtotal); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE productos SET stock = stock + ? WHERE id = ?`, it.Cant, it.ProductoID); err != nil {
			return err
		}
	}

	if mov != nil {
		mov.Tipo, mov.Monto = "salida", d.Total
		mov.Motivo = fmt.Sprintf("Devolución ticket #%d", d.VentaID)
		if _, err := tx.Exec(`INSERT INTO movs_caja (usuario_id, fecha, tipo, monto, motivo) VALUES (?, ?, ?, ?, ?)`,
			mov.UsuarioID, mov.Fecha, mov.Tipo, mov.Monto, mov.Motivo); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// TieneDevoluciones dice si una venta ya tuvo alguna devolucion
func (s *Store) TieneDevoluciones(ventaID int64) (bool, error) {
	var n int
	err := s.conn.QueryRow(`SELECT COUNT(*) FROM devoluciones WHERE venta_id = ?`, ventaID).Scan(&n)
	return n > 0, err
}
