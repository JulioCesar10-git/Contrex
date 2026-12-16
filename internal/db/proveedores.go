package db

import (
	"errors"
	"strings"
)

var ErrNoProveedor = errors.New("Proveedor no encontrado")

type Proveedor struct {
	ID       int64
	Nombre   string
	Tipo     string
	Telefono string // 10 dígitos
	Correo   string
	CP       string
	Estado   string
	Colonia  string
	Calle    string
	Numero   string
}

// ProvRes es un proveedor con sus numeros para la lista
type ProvRes struct {
	Proveedor
	Productos int64 // cuantos productos surte
	Bajos     int64 // cuántos de esos tienen stock bajo
}

func nulo(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// Proveedores regresa todos, con cuantos productos tienen y cuantos hay que resurtir.
func (s *Store) Proveedores() ([]ProvRes, error) {
	filas, err := s.conn.Query(`
		SELECT pr.id, pr.nombre, pr.tipo, pr.telefono, pr.correo, pr.cp, pr.estado,
		       pr.colonia, pr.calle, pr.numero,
		       COUNT(p.id),
		       COALESCE(SUM(CASE WHEN p.stock <= p.stock_minimo THEN 1 ELSE 0 END), 0)
		FROM proveedores pr
		LEFT JOIN productos p ON p.proveedor_id = pr.id AND p.activo = 1
		GROUP BY pr.id
		ORDER BY pr.nombre`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var ps []ProvRes
	for filas.Next() {
		var r ProvRes
		if err := filas.Scan(&r.ID, &r.Nombre, &r.Tipo, &r.Telefono, &r.Correo, &r.CP, &r.Estado,
			&r.Colonia, &r.Calle, &r.Numero, &r.Productos, &r.Bajos); err != nil {
			return nil, err
		}
		ps = append(ps, r)
	}
	return ps, filas.Err()
}

// CrearProveedor guarda uno nuevo y le asigna su ID
func (s *Store) CrearProveedor(p *Proveedor) error {
	if strings.TrimSpace(p.Nombre) == "" {
		return errors.New("el nombre del proveedor es obligatorio")
	}
	res, err := s.conn.Exec(`
		INSERT INTO proveedores (nombre, tipo, telefono, correo, cp, estado, colonia, calle, numero)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Nombre, p.Tipo, p.Telefono, p.Correo, p.CP, p.Estado, p.Colonia, p.Calle, p.Numero)
	if err != nil {
		return err
	}
	p.ID, err = res.LastInsertId()
	return err
}

// ActualizarProveedor guarda los cambios
func (s *Store) ActualizarProveedor(p Proveedor) error {
	if strings.TrimSpace(p.Nombre) == "" {
		return errors.New("el nombre del proveedor es obligatorio")
	}
	res, err := s.conn.Exec(`
		UPDATE proveedores
		SET nombre = ?, tipo = ?, telefono = ?, correo = ?, cp = ?, estado = ?,
		    colonia = ?, calle = ?, numero = ?
		WHERE id = ?`,
		p.Nombre, p.Tipo, p.Telefono, p.Correo, p.CP, p.Estado, p.Colonia, p.Calle, p.Numero, p.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoProveedor
	}
	return nil
}

// BorrarProveedor lo elimina
func (s *Store) BorrarProveedor(id int64) error {
	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE productos SET proveedor_id = NULL WHERE proveedor_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM proveedores WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoProveedor
	}
	return tx.Commit()
}
