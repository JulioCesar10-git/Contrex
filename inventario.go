package main

import (
	"errors"
	"strings"

	"contrex/internal/db"
	"contrex/internal/models"
)

var ErrCodigo = errors.New("ya existe otro producto con ese código")

type Inventario struct {
	store *db.Store
	ses   *Sesion
}

type Prod struct {
	ID        int64  `json:"id"`
	Codigo    string `json:"codigo"`
	Nombre    string `json:"nombre"`
	Precio    int64  `json:"precio"`
	Costo     int64  `json:"costo"`
	Stock     int64  `json:"stock"`
	Minimo    int64  `json:"minimo"`
	Bajo      bool   `json:"bajo"` // true si hay que resurtir
	Categoria string `json:"categoria"`
	Marca     string `json:"marca"`
	Caducidad string `json:"caducidad"` // AAAA-MM o "" si no caduca
	Imagen    string `json:"imagen"`    // Data URL de la foto o ""
	Proveedor int64  `json:"proveedor"`
}

// aProd convierte el modelo de la base de datos al formato de React
func aProd(p models.Producto) Prod {
	return Prod{
		ID: p.ID, Codigo: p.CodigoBarras, Nombre: p.Nombre,
		Precio: p.PrecioCentavos, Costo: p.CostoCentavos,
		Stock: p.Stock, Minimo: p.StockMinimo, Bajo: p.StockBajo(),
		Categoria: p.Categoria, Marca: p.Marca, Caducidad: p.Caducidad,
		Imagen: p.Imagen, Proveedor: p.ProveedorID,
	}
}

// aProds convierte una lista
func aProds(ps []models.Producto) []Prod {
	out := make([]Prod, 0, len(ps))
	for _, p := range ps {
		out = append(out, aProd(p))
	}
	return out
}

// Buscar regresa los productos
func (v *Inventario) Buscar(txt string) ([]Prod, error) {
	ps, err := v.store.BuscarProductos(strings.TrimSpace(txt))
	return aProds(ps), err
}

// Bajos regresa los productos que hay que resurtir
func (v *Inventario) Bajos() ([]Prod, error) {
	ps, err := v.store.ProductosConStockBajo()
	return aProds(ps), err
}

// Guardar crea el producto si su ID es 0, o lo actualiza si ya existe
func (v *Inventario) Guardar(p Prod) (Prod, error) {
	if !v.ses.admin() {
		return Prod{}, ErrPermiso
	}
	m := models.Producto{
		ID:             p.ID,
		CodigoBarras:   strings.TrimSpace(p.Codigo),
		Nombre:         strings.TrimSpace(p.Nombre),
		PrecioCentavos: p.Precio,
		CostoCentavos:  p.Costo,
		Stock:          p.Stock,
		StockMinimo:    p.Minimo,
		Activo:         true,
		Categoria:      strings.TrimSpace(p.Categoria),
		Marca:          strings.TrimSpace(p.Marca),
		Caducidad:      p.Caducidad,
		Imagen:         p.Imagen,
		ProveedorID:    p.Proveedor,
	}
	if err := m.Validar(); err != nil {
		return Prod{}, err
	}

	otro, err := v.store.ProductoPorCodigo(m.CodigoBarras)
	if err == nil && otro.ID != m.ID {
		return Prod{}, ErrCodigo
	}
	if err != nil && !errors.Is(err, db.ErrProductoNoEncontrado) {
		return Prod{}, err
	}

	if m.ID == 0 {
		err = v.store.CrearProducto(&m)
	} else {
		err = v.store.ActualizarProducto(m)
	}
	if err != nil {
		return Prod{}, err
	}
	return aProd(m), nil
}
