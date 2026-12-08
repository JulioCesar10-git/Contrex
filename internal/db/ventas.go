package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"contrex/internal/models"
)

var (
	ErrSinStock = errors.New("no hay suficiente stock")
	ErrNoVenta  = errors.New("venta no encontrada")
	ErrVacia    = errors.New("la venta no tiene productos")
)

const fmtFecha = "2006-01-02 15:04:05"

// GuardarVenta guarda el ticket, sus renglones y descuenta el stock
func (s *Store) GuardarVenta(v *models.Venta) error {
	if len(v.Detalles) == 0 {
		return ErrVacia
	}
	if v.Fecha.IsZero() {
		v.Fecha = time.Now()
	}

	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	// Si algo falla y salimos antes del Commit, Rollback deshace todo
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO ventas (usuario_id, total_centavos, pagado_centavos, cambio_centavos, metodo_pago, fecha)
		VALUES (?, ?, ?, ?, ?, ?)`,
		v.UsuarioID, v.TotalCentavos, v.PagadoCentavos, v.CambioCentavos,
		string(v.MetodoPago), v.Fecha.Format(fmtFecha))
	if err != nil {
		return fmt.Errorf("no se pudo guardar la venta: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	for i := range v.Detalles {
		d := &v.Detalles[i] // puntero: así le escribimos el ID al renglón original
		d.VentaID = id

		res, err := tx.Exec(`
			INSERT INTO detalle_venta (venta_id, producto_id, cantidad, precio_unitario_centavos, subtotal_centavos)
			VALUES (?, ?, ?, ?, ?)`,
			id, d.ProductoID, d.Cantidad, d.PrecioUnitarioCentavos, d.SubtotalCentavos)
		if err != nil {
			return fmt.Errorf("no se pudo guardar el renglón: %w", err)
		}
		if d.ID, err = res.LastInsertId(); err != nil {
			return err
		}

		// Descuenta el stock SOLO si alcanza (
		// Si no alcanza, no se cambia ninguna fila y lo detectamos abajo
		res, err = tx.Exec(`
			UPDATE productos SET stock = stock - ?
			WHERE id = ? AND stock >= ?`,
			d.Cantidad, d.ProductoID, d.Cantidad)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("producto %d: %w", d.ProductoID, ErrSinStock)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("no se pudo confirmar la venta: %w", err)
	}
	v.ID = id
	return nil
}

// Venta busca un ticket por su ID, con todos sus renglones
// Sirve para reimprimir tickets y para los reportes
func (s *Store) Venta(id int64) (models.Venta, error) {
	var v models.Venta
	var metodo, fecha string

	err := s.conn.QueryRow(`
		SELECT id, usuario_id, total_centavos, pagado_centavos, cambio_centavos, metodo_pago, fecha
		FROM ventas WHERE id = ?`, id).
		Scan(&v.ID, &v.UsuarioID, &v.TotalCentavos, &v.PagadoCentavos,
			&v.CambioCentavos, &metodo, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNoVenta
	}
	if err != nil {
		return v, err
	}

	v.MetodoPago = models.MetodoPago(metodo) // convierte el texto a nuestro tipo
	if v.Fecha, err = time.ParseInLocation(fmtFecha, fecha, time.Local); err != nil {
		return v, fmt.Errorf("fecha inválida %q: %w", fecha, err)
	}

	filas, err := s.conn.Query(`
		SELECT id, venta_id, producto_id, cantidad, precio_unitario_centavos, subtotal_centavos
		FROM detalle_venta WHERE venta_id = ? ORDER BY id`, id)
	if err != nil {
		return v, err
	}
	defer filas.Close()

	for filas.Next() {
		var d models.DetalleVenta
		if err := filas.Scan(&d.ID, &d.VentaID, &d.ProductoID, &d.Cantidad,
			&d.PrecioUnitarioCentavos, &d.SubtotalCentavos); err != nil {
			return v, err
		}
		v.Detalles = append(v.Detalles, d)
	}
	return v, filas.Err()
}
