package services

import (
	"errors"

	"contrex/internal/models"
)

// Errores que pude dar el carrito
var (
	ErrCant     = errors.New("La cantidad debe ser mayor a cero")
	ErrSinStock = errors.New("No hay suficiente stock")
	ErrNoEsta   = errors.New("El producto no esta en el carrito")
	ErrPago     = errors.New("El pago no alcanza para el total")
)

// Item del carrito para un producto y ver cuantas piezas lleva
type Item struct {
	Prod models.Producto
	Cant int64
}

// Subtotal
func (i Item) Subtotal() int64 {
	return i.Prod.PrecioCentavos * i.Cant
}

// Guarda los productos de la venta actual
type Carrito struct {
	items []Item
}

// Regresa la posicion del producto en el carrito
func (c *Carrito) buscar(id int64) int {
	for i, it := range c.items {
		if it.Prod.ID == id {
			return i
		}
	}
	return -1
}

// Mete piezas de un producto
func (c *Carrito) Agregar(p models.Producto, cant int64) error {
	if cant <= 0 {
		return ErrCant
	}

	i := c.buscar(p.ID)
	if i == -1 {
		if cant > p.Stock {
			return ErrSinStock
		}
		c.items = append(c.items, Item{Prod: p, Cant: cant})
		return nil
	}

	nueva := c.items[i].Cant + cant
	if nueva > p.Stock {
		return ErrSinStock
	}
	c.items[i].Cant = nueva
	return nil
}

// Pone una cantidad exacta
func (c *Carrito) Cambiar(id, cant int64) error {
	if cant <= 0 {
		return ErrCant
	}
	i := c.buscar(id)
	if i == -1 {
		return ErrNoEsta
	}
	if cant > c.items[i].Prod.Stock {
		return ErrSinStock
	}
	c.items[i].Cant = cant
	return nil
}

// Quita un producto completo del carrito
func (c *Carrito) Quitar(id int64) error {
	i := c.buscar(id)
	if i == -1 {
		return ErrNoEsta
	}
	c.items = append(c.items[:i], c.items[i+1:]...)
	return nil
}

// Regresa una copia
func (c *Carrito) Items() []Item {
	copia := make([]Item, len(c.items))
	copy(copia, c.items)
	return copia
}

// Suma todos los subtotales
func (c *Carrito) Total() int64 {
	var t int64
	for _, it := range c.items {
		t += it.Subtotal()
	}
	return t
}

// Cuenta cuantos articulos lleva en total
func (c *Carrito) Piezas() int64 {
	var n int64
	for _, it := range c.items {
		n += it.Cant
	}
	return n
}

// FUncion para ver si el carrito esta vacio
func (c *Carrito) Vacio() bool {
	return len(c.items) == 0
}

// Borra todo, despues de cobrar o cancelar la venta
func (c *Carrito) Vaciar() {
	c.items = nil
}

// Calcula el cambio que se le regresa al cliente
func Cambio(total, pagado int64) (int64, error) {
	if pagado < total {
		return 0, ErrPago
	}
	return pagado - total, nil
}
