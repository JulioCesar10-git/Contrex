package main

import (
	"errors"
	"sync"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

type Caja struct {
	mu    sync.Mutex // Wails puede llamar metodos al mismo tiempo
	store *db.Store
	uid   int64 // Cajerp que esta cobrando
	c     services.Carrito
}

// Fila de la tabla del carrito
type Renglon struct {
	ID       int64  `json:"id"`
	Codigo   string `json:"codigo"`
	Nombre   string `json:"nombre"`
	Cant     int64  `json:"cant"`
	Precio   int64  `json:"precio"`   // Centavos
	Subtotal int64  `json:"subtotal"` // Centavos
}

// Es todo lo que la pantalla necesita para dibujar el carrito
type Estado struct {
	Items  []Renglon `json:"items"`
	Total  int64     `json:"total"`
	Piezas int64     `json:"piezas"`
}

// Resultado de un cobro
type Ticket struct {
	ID     int64 `json:"id"`
	Total  int64 `json:"total"`
	Pagado int64 `json:"pagado"`
	Cambio int64 `json:"cambio"`
}

func NuevaCaja(store *db.Store) (*Caja, error) {
	u, err := store.UsuarioPor("cajero1")
	if errors.Is(err, db.ErrNoUsuario) {
		u = models.Usuario{Nombre: "Cajero de prueba", Usuario: "cajero1", PasswordHash: "-", Rol: models.RolCajero}
		err = store.CrearUsuario(&u)
	}
	if err != nil {
		return nil, err
	}
	return &Caja{store: store, uid: u.ID}, nil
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

// Regresa el carrito como esta
func (k *Caja) Ver() Estado {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.estado()
}

// Busca el codigo y agrega 1 pieza al carrito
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

// Suma una pieza de un producto por su ID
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

// Pone una cantidad exacta a un producto del carrito
func (k *Caja) Cambiar(id, cant int64) (Estado, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	err := k.c.Cambiar(id, cant)
	return k.estado(), err
}

// Quita un producto del carrito
func (k *Caja) Quitar(id int64) (Estado, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	err := k.c.Quitar(id)
	return k.estado(), err
}

// Vacio el carrito sin cobrar
func (k *Caja) Cancelar() Estado {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.c.Vaciar()
	return k.estado()
}

// Cierra la venta, pagado va en centavos
func (k *Caja) Cobrar(pagado int64, metodo string) (Ticket, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	v, err := services.Cobrar(k.store, &k.c, k.uid, models.MetodoPago(metodo), pagado)
	if err != nil {
		return Ticket{}, err
	}
	return Ticket{ID: v.ID, Total: v.TotalCentavos, Pagado: v.PagadoCentavos, Cambio: v.CambioCentavos}, nil
}
