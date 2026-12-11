package main

import (
	"errors"
	"strings"

	"contrex/internal/db"
	"contrex/internal/models"
)

var ErrCodigo = errors.New("Ya existe otro producto con ese codigo")

type Inventario struct {
	store *db.Store
}

type Prod struct {
	ID     int64  `json:"id"`
	Codigo string `json:"codigo"`
	Nombre string `json:"nombre"`
	Precio int64  `json:"precio"`
	Costo  int64  `json:"costo"`
	Stock  int64  `json:"stock"`
	Minimo int64  `json:"minimo"`
	Bajo   bool   `json:"bajo"`
}

func aProd(p models.Producto) Prod {
	return Prod{
		ID: p.ID, Codigo: p.CodigoBarras, Nombre: p.Nombre,
		Precio: p.PrecioCentavos, Costo: p.CostoCentavos,
		Stock: p.Stock, Minimo: p.StockMinimo, Bajo: p.StockBajo(),
	}
}

func aProds(ps []models.Producto) []Prod {
	out := make([]Prod, 0, len(ps))
	for _, p := range ps {
		out = append(out, aProd(p))
	}
	return out
}

func (v *Inventario) Buscar(txt string) ([]Prod, error) {
	ps, err := v.store.BuscarProductos(strings.TrimSpace(txt))
	return aProds(ps), err
}

func (v *Inventario) Bajos() ([]Prod, error) {
	ps, err := v.store.ProductosConStockBajo()
	return aProds(ps), err
}

func (v *Inventario) Guardar(p Prod) (Prod, error) {
	m := models.Producto{
		ID:             p.ID,
		CodigoBarras:   strings.TrimSpace(p.Codigo),
		Nombre:         strings.TrimSpace(p.Nombre),
		PrecioCentavos: p.Precio,
		CostoCentavos:  p.Costo,
		Stock:          p.Stock,
		StockMinimo:    p.Minimo,
		Activo:         true,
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
