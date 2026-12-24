package main

import (
	"errors"
	"time"

	"contrex/internal/db"
	"contrex/internal/ticket"
)

var ErrNoEsTuyo = errors.New("Solo pudes reimprimir tus tickets de hoy")

// Arma el ticket de una venta guardada
func textoVenta(store *db.Store, c AConf, id int64, nota string) (string, error) {
	tk, err := store.TicketPorID(id)
	if err != nil {
		return "", err
	}
	vt, err := store.Venta(id) // De aqui sale cuanto pago y el cambio
	if err != nil {
		return "", err
	}
	ls, err := store.Lineas(id)
	if err != nil {
		return "", err
	}

	v := ticket.Venta{Folio: tk.ID, Cajero: tk.Cajero, Metodo: tk.Metodo, Total: tk.Total,
		Pagado: vt.PagadoCentavos, Cambio: vt.CambioCentavos, Nota: nota}
	if f, err := time.Parse("2006-01-02 15:04:05", tk.Fecha); err == nil {
		v.Fecha = f.Format("02/01/2006 12:04")
	}
	for _, l := range ls {
		v.Lineas = append(v.Lineas, ticket.Linea{Nombre: l.Nombre, Cant: l.Cant, Precio: l.Precio, Subtotal: l.Subtotal})
	}
	return ticket.Texto(negocio(c), v, c.Ancho), nil
}

// Manda otra vez el ticket a la impresora, marcado como reimpresion
func reimprimir(store *db.Store, id int64) error {
	c, err := leerConf(store)
	if err != nil {
		return err
	}
	if c.Impresora == "" {
		return errors.New("No hay impresora, elígela en ajustes → Impresora")
	}
	tk, err := store.TicketPorID(id)
	if err != nil {
		return err
	}
	nota := "REIMPRESIÓN"
	if tk.Cancelada {
		nota = "CANCELADA · REIMPRESIÓN"
	}
	txt, err := textoVenta(store, c, id, nota)
	if err != nil {
		return err
	}
	return imprimir(c.Impresora, txt)
}

// Reimprimir --Admin-- vuelve a imprimir cualquier ticket
func (v *Ventas) Reimprimir(id int64) error {
	if !v.ses.admin() {
		return ErrPermiso
	}
	return reimprimir(v.store, id)
}

// Reimprimir --Cajero-- vuelve a imprimir uso de sus tickets de hoy
func (k *Caja) Reimprimir(id int64) error {
	uid := k.ses.id()
	if uid == 0 {
		return ErrSinSesion
	}
	vt, err := k.store.Venta(id)
	if err != nil {
		return err
	}
	if !k.ses.admin() && (vt.UsuarioID != uid || vt.Fecha.Format(dia) != time.Now().Format(dia)) {
		return ErrNoEsTuyo
	}
	return reimprimir(k.store, id)
}
