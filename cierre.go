package main

import (
	"errors"
	"time"

	"contrex/internal/db"
)

// El cajero hace su corte de caja a ciegas, cuenta el efectivo sin ver
// cuánto deberia haber Solo al guardar ve si cuadró, falto o sobro

type RMiCorte struct {
	Abierta bool   `json:"abierta"` // abrió caja hoy
	Hora    string `json:"hora"`    // a qué hora abrió
	Tickets int64  `json:"tickets"` // ventas que hizo hoy
	Hecho   bool   `json:"hecho"`   // ya hay corte
	Corte   RCorte `json:"corte"`   // el resultado (solo si Hecho)
}

func (k *Caja) MiCorte() (RMiCorte, error) {
	uid := k.ses.id()
	if uid == 0 {
		return RMiCorte{}, ErrSinSesion
	}
	hoy := time.Now().Format(dia)

	var r RMiCorte
	ap, err := k.store.AperturaDe(uid, hoy)
	if err != nil || ap == nil {
		return r, err
	}
	r.Abierta, r.Hora = true, ap.Hora

	c, err := k.store.CorteDe(uid, hoy)
	if err != nil {
		return r, err
	}
	if c != nil {
		r.Hecho, r.Corte, r.Tickets = true, aRCorte(*c), c.Tickets
		return r, nil
	}
	m, err := k.store.MovimientosDia(uid, hoy)
	r.Tickets = m.Tickets
	return r, err
}

func (k *Caja) CerrarCaja(contado int64, notas string) (RCorte, error) {
	uid := k.ses.id()
	if uid == 0 {
		return RCorte{}, ErrSinSesion
	}
	if err := k.abierta(uid); err != nil {
		if errors.Is(err, ErrCajaCerrada) {
			return RCorte{}, errors.New("no has abierto caja hoy")
		}
		return RCorte{}, err
	}
	hoy := time.Now().Format(dia)
	c := db.Corte{UsuarioID: uid, Fecha: hoy, Contado: contado, Notas: notas, HechoPor: uid}
	if err := k.store.GuardarCorte(&c); err != nil {
		return RCorte{}, err
	}
	if u := k.ses.Actual(); u != nil {
		c.Cajero = u.Nombre
	}
	return aRCorte(c), nil
}
