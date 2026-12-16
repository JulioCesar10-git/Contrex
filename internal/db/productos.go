package db

import (
	"database/sql"
	"errors"
	"fmt"

	"contrex/internal/models"
)

var ErrProductoNoEncontrado = errors.New("Producto no encontrado")

const columnasProducto = `id, codigo_barras, nombre, precio_centavos, costo_centavos,
	stock, stock_minimo, activo, categoria, marca, caducidad, imagen,
	COALESCE(proveedor_id, 0)`

type escaner interface {
	Scan(dest ...any) error
}

func escanearProducto(e escaner) (models.Producto, error) {
	var p models.Producto
	err := e.Scan(&p.ID, &p.CodigoBarras, &p.Nombre, &p.PrecioCentavos,
		&p.CostoCentavos, &p.Stock, &p.StockMinimo, &p.Activo,
		&p.Categoria, &p.Marca, &p.Caducidad, &p.Imagen,
		&p.ProveedorID)
	return p, err
}

func (s *Store) CrearProducto(p *models.Producto) error {
	if err := p.Validar(); err != nil {
		return err
	}

	res, err := s.conn.Exec(`
		INSERT INTO productos (codigo_barras, nombre, precio_centavos, costo_centavos, stock, stock_minimo,
					categoria, marca, caducidad, imagen, proveedor_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.CodigoBarras, p.Nombre, p.PrecioCentavos, p.CostoCentavos, p.Stock, p.StockMinimo,
		p.Categoria, p.Marca, p.Caducidad, p.Imagen, nulo(p.ProveedorID))
	if err != nil {
		return fmt.Errorf("No se pudo guardar el producto %q: %w", p.Nombre, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = id
	p.Activo = true
	return nil
}

func (s *Store) ActualizarProducto(p models.Producto) error {
	if err := p.Validar(); err != nil {
		return err
	}
	res, err := s.conn.Exec(`
		UPDATE productos
		SET codigo_barras = ?, nombre = ?, precio_centavos = ?, costo_centavos = ?,
		    stock = ?, stock_minimo = ?, activo = ?, categoria = ?, marca = ?,
			caducidad = ?, imagen = ?, proveedor_id = ?
		WHERE id = ?`,
		p.CodigoBarras, p.Nombre, p.PrecioCentavos, p.CostoCentavos,
		p.Stock, p.StockMinimo, p.Activo, p.Categoria, p.Marca, p.Caducidad, p.Imagen, nulo(p.ProveedorID), p.ID)
	if err != nil {
		return fmt.Errorf("No se pudo actualizar el producto: %w", err)
	}
	if filas, _ := res.RowsAffected(); filas == 0 {
		return ErrProductoNoEncontrado
	}
	return nil
}

func (s *Store) ProductoPorCodigo(codigo string) (models.Producto, error) {
	fila := s.conn.QueryRow(
		`SELECT `+columnasProducto+` FROM productos WHERE codigo_barras = ? AND activo = 1`,
		codigo)

	p, err := escanearProducto(fila)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Producto{}, ErrProductoNoEncontrado
	}
	return p, err
}

func (s *Store) ProductoPorID(id int64) (models.Producto, error) {
	fila := s.conn.QueryRow(
		`SELECT `+columnasProducto+` FROM productos WHERE id = ? AND activo = 1`, id)

	p, err := escanearProducto(fila)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Producto{}, ErrProductoNoEncontrado
	}
	return p, err
}

func (s *Store) BuscarProductos(texto string) ([]models.Producto, error) {
	patron := "%" + texto + "%"
	filas, err := s.conn.Query(
		`SELECT `+columnasProducto+` FROM productos
		 WHERE activo = 1 AND (nombre LIKE ? OR codigo_barras LIKE ?)
		 ORDER BY nombre
		 LIMIT 1000`,
		patron, patron)
	if err != nil {
		return nil, err
	}
	return leerProductos(filas)
}

func (s *Store) ProductosConStockBajo() ([]models.Producto, error) {
	filas, err := s.conn.Query(
		`SELECT ` + columnasProducto + ` FROM productos
		 WHERE activo = 1 AND stock <= stock_minimo
		 ORDER BY stock`)
	if err != nil {
		return nil, err
	}
	return leerProductos(filas)
}

func leerProductos(filas *sql.Rows) ([]models.Producto, error) {
	defer filas.Close() // "defer" = ejecuta esto al terminar la función, pase lo que pase

	var productos []models.Producto
	for filas.Next() {
		p, err := escanearProducto(filas)
		if err != nil {
			return nil, err
		}
		productos = append(productos, p)
	}
	return productos, filas.Err()
}
