package main

import (
	"sync"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

// Caja es el servicio que usa la pantalla de cobro
type Caja struct {
	mu    sync.Mutex // Wails puede llamar métodos al mismo tiempo, esto evita choques
	store *db.Store
	ses   *Sesion // para saber quién está cobrando
	c     services.Carrito
}

// Renglon es una fila de la tabla del carrito
type Renglon struct {
	ID       int64  `json:"id"`
	Codigo   string `json:"codigo"`
	Nombre   string `json:"nombre"`
	Cant     int64  `json:"cant"`
	Precio   int64  `json:"precio"`   // centavos
	Subtotal int64  `json:"subtotal"` // centavos
}

// Estado es todo lo que la pantalla necesita para dibujar el carrito
type Estado struct {
	Items  []Renglon `json:"items"`
	Total  int64     `json:"total"`
	Piezas int64     `json:"piezas"`
}

// Ticket es el resultado de un cobro
type Ticket struct {
	ID     int64 `json:"id"`
	Total  int64 `json:"total"`
	Pagado int64 `json:"pagado"`
	Cambio int64 `json:"cambio"`
}

func NuevaCaja(store *db.Store, ses *Sesion) *Caja {
	return &Caja{store: store, ses: ses}
}

// estado arma el Estado actual
func (k *Caja) estado() Estado {
	items := k.c.Items()
	e := Estado{
		Items:  make([]Renglon, 0, len(items)),
		Total:  k.c.Total(),
		Piezas: k.c.Piezas(),
	}
	for _, it := range items {
		e.Items = append(e.Items, Renglon{
			ID:       it.Prod.ID,
			Codigo:   it.Prod.CodigoBarras,
			Nombre:   it.Prod.Nombre,
			Cant:     it.Cant,
			Precio:   it.Prod.PrecioCentavos,
			Subtotal: it.Subtotal(),
		})
	}
	return e
}

// Ver regresa el carrito como esta
func (k *Caja) Ver() Estado {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.estado()
}

// Escanear busca el código y agrega 1 pieza al carrito
func (k *Caja) Escanear(cod string) (Estado, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	p, err := k.store.ProductoPorCodigo(cod)
	if err != nil {
		return k.estado(), err
	}
	err = k.c.Agregar(p, 1)
	return k.estado(), err
}

// Agregar suma 1 pieza de un producto por su ID
func (k *Caja) Agregar(id int64) (Estado, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	p, err := k.store.ProductoPorID(id)
	if err != nil {
		return k.estado(), err
	}
	err = k.c.Agregar(p, 1)
	return k.estado(), err
}

// Cambiar pone una cantidad exacta a un producto del carrito
func (k *Caja) Cambiar(id, cant int64) (Estado, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	err := k.c.Cambiar(id, cant)
	return k.estado(), err
}

// Quitar saca un producto del carrito
func (k *Caja) Quitar(id int64) (Estado, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	err := k.c.Quitar(id)
	return k.estado(), err
}

// Cancelar vacía el carrito sin cobrar
func (k *Caja) Cancelar() Estado {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.c.Vaciar()
	return k.estado()
}

// Cobrar cierra la venta
func (k *Caja) Cobrar(pagado int64, metodo string) (Ticket, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	uid := k.ses.id()
	if uid == 0 {
		return Ticket{}, ErrSinSesion
	}
	if err := k.abierta(uid); err != nil {
		return Ticket{}, err
	}
	v, err := services.Cobrar(k.store, &k.c, uid, models.MetodoPago(metodo), pagado)
	if err != nil {
		go imprimirVenta(k.store, v.ID, v.PagadoCentavos, v.CambioCentavos) // Imprime en segundo plano
		return Ticket{}, err
	}
	return Ticket{ID: v.ID, Total: v.TotalCentavos, Pagado: v.PagadoCentavos, Cambio: v.CambioCentavos}, nil
}
