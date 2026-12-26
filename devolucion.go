package main

import (
	"errors"
	"strings"
	"time"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

// Devoluciones desde la Caja. si las hace un cajero, las autoriza un admin
var (
	ErrAutoriza      = errors.New("usuario o contraseña de administrador incorrectos")
	ErrConDevolucion = errors.New("esta venta ya tiene devoluciones: no se puede cancelar")
)

// RLineaDev es un producto del ticket en la ventana de devolucion
type RLineaDev struct {
	ProductoID int64  `json:"productoId"`
	Nombre     string `json:"nombre"`
	Vendida    int64  `json:"vendida"`
	Devuelta   int64  `json:"devuelta"`
	Precio     int64  `json:"precio"`
}

// RVentaDev es el ticket que se va a devolver
type RVentaDev struct {
	ID        int64       `json:"id"`
	Fecha     string      `json:"fecha"`
	Cajero    string      `json:"cajero"`
	Metodo    string      `json:"metodo"`
	Total     int64       `json:"total"`
	Cancelada bool        `json:"cancelada"`
	Lineas    []RLineaDev `json:"lineas"`
}

// RItemDev es cuántas piezas de un producto se devuelven
type RItemDev struct {
	ProductoID int64 `json:"productoId"`
	Cant       int64 `json:"cant"`
}

// RDevForm es lo que manda React para hacer la devolucion
type RDevForm struct {
	VentaID    int64      `json:"ventaId"`
	Items      []RItemDev `json:"items"`
	Motivo     string     `json:"motivo"`
	AdmUsuario string     `json:"admUsuario"`
	AdmClave   string     `json:"admClave"`
}

// RDev es el resultado
type RDev struct {
	ID     int64  `json:"id"`
	Total  int64  `json:"total"`
	Metodo string `json:"metodo"`
}

// BuscarVenta trae un ticket para devolverlo
func (k *Caja) BuscarVenta(id int64) (RVentaDev, error) {
	if k.ses.id() == 0 {
		return RVentaDev{}, ErrSinSesion
	}
	tk, err := k.store.TicketPorID(id)
	if err != nil {
		return RVentaDev{}, err
	}
	ls, err := k.store.LineasDev(id)
	if err != nil {
		return RVentaDev{}, err
	}
	r := RVentaDev{ID: tk.ID, Cajero: tk.Cajero, Metodo: tk.Metodo, Total: tk.Total, Cancelada: tk.Cancelada, Lineas: []RLineaDev{}}
	if f, err := time.Parse("2006-01-02 15:04:05", tk.Fecha); err == nil {
		r.Fecha = f.Format("02/01/2006 15:04")
	}
	for _, l := range ls {
		r.Lineas = append(r.Lineas, RLineaDev{ProductoID: l.ProductoID, Nombre: l.Nombre, Vendida: l.Vendida, Devuelta: l.Devuelta, Precio: l.Precio})
	}
	return r, nil
}

func (k *Caja) autorizar(usuario, clave string) (int64, error) {
	if k.ses.admin() {
		return k.ses.id(), nil
	}
	u, err := k.store.UsuarioPor(strings.TrimSpace(usuario))
	if err != nil || !u.Activo || u.Rol != models.RolAdmin || !services.Verificar(u.PasswordHash, clave) {
		return 0, ErrAutoriza
	}
	return u.ID, nil
}

// Devolver regresa piezas de un ticket al stock
func (k *Caja) Devolver(f RDevForm) (RDev, error) {
	uid := k.ses.id()
	if uid == 0 {
		return RDev{}, ErrSinSesion
	}
	if strings.TrimSpace(f.Motivo) == "" {
		return RDev{}, db.ErrDevMotivo
	}
	aut, err := k.autorizar(f.AdmUsuario, f.AdmClave)
	if err != nil {
		return RDev{}, err
	}
	vt, err := k.store.Venta(f.VentaID)
	if err != nil {
		return RDev{}, err
	}

	ahora := time.Now().Format("2006-01-02 15:04:05")
	d := db.Devolucion{VentaID: f.VentaID, UsuarioID: uid, Autorizo: aut, Fecha: ahora,
		Metodo: string(vt.MetodoPago), Motivo: f.Motivo}
	for _, it := range f.Items {
		d.Items = append(d.Items, db.ItemDev{ProductoID: it.ProductoID, Cant: it.Cant})
	}

	// En efectivo el dinero sale de la caja
	var mov *db.MovCaja
	if vt.MetodoPago == models.PagoEfectivo {
		if err := k.abierta(uid); err != nil {
			return RDev{}, err
		}
		t, err := k.turno(uid)
		if err != nil {
			return RDev{}, err
		}
		if total := totalDev(k.store, d); total > t.EnCaja {
			return RDev{}, ErrSinEfectivo
		}
		mov = &db.MovCaja{UsuarioID: uid, Fecha: ahora}
	}

	if err := k.store.Devolver(&d, mov); err != nil {
		return RDev{}, err
	}
	return RDev{ID: d.ID, Total: d.Total, Metodo: d.Metodo}, nil
}

// totalDev calcula cuanto se va a devolver
func totalDev(store *db.Store, d db.Devolucion) int64 {
	ls, err := store.LineasDev(d.VentaID)
	if err != nil {
		return 0
	}
	precio := map[int64]int64{}
	for _, l := range ls {
		precio[l.ProductoID] = l.Precio
	}
	var t int64
	for _, it := range d.Items {
		if it.Cant > 0 {
			t += precio[it.ProductoID] * it.Cant
		}
	}
	return t
}
