package main

import (
	"errors"
	"time"

	"contrex/internal/db"
)

// Apertura de caja y entradas/salidas de efectivo del cajero que tiene la sesion
var (
	ErrCajaCerrada = errors.New("abre la caja antes de cobrar")
	ErrCajaCortada = errors.New("ya se hizo el corte de caja de hoy: la caja está cerrada")
	ErrSinEfectivo = errors.New("no hay tanto efectivo en la caja")
)

type RMovCaja struct {
	ID     int64  `json:"id"`
	Hora   string `json:"hora"`
	Tipo   string `json:"tipo"`
	Monto  int64  `json:"monto"`
	Motivo string `json:"motivo"`
}

type RTurno struct {
	Abierta  bool       `json:"abierta"`
	Cerrada  bool       `json:"cerrada"`
	Hora     string     `json:"hora"`
	Fondo    int64      `json:"fondo"`
	Ventas   int64      `json:"ventas"`
	Entradas int64      `json:"entradas"`
	Salidas  int64      `json:"salidas"`
	EnCaja   int64      `json:"enCaja"`
	Movs     []RMovCaja `json:"movs"`
}

func (k *Caja) abierta(uid int64) error {
	hoy := time.Now().Format(dia)
	c, err := k.store.CorteDe(uid, hoy)
	if err != nil {
		return err
	}
	if c != nil {
		return ErrCajaCortada
	}
	ap, err := k.store.AperturaDe(uid, hoy)
	if err != nil {
		return err
	}
	if ap == nil {
		return ErrCajaCerrada
	}
	return nil
}

func (k *Caja) turno(uid int64) (RTurno, error) {
	hoy := time.Now().Format(dia)
	t := RTurno{Movs: []RMovCaja{}}

	ap, err := k.store.AperturaDe(uid, hoy)
	if err != nil || ap == nil {
		return t, err
	}
	c, err := k.store.CorteDe(uid, hoy)
	if err != nil {
		return t, err
	}
	m, err := k.store.MovimientosDia(uid, hoy)
	if err != nil {
		return t, err
	}
	ms, err := k.store.MovsCaja(uid, hoy)
	if err != nil {
		return t, err
	}

	t.Abierta, t.Cerrada, t.Hora, t.Fondo = true, c != nil, ap.Hora, ap.Fondo
	t.Ventas, t.Entradas, t.Salidas = m.Efectivo, m.Entradas, m.Salidas
	t.EnCaja = m.Esperado(ap.Fondo)
	for _, x := range ms {
		t.Movs = append(t.Movs, RMovCaja{ID: x.ID, Hora: x.Fecha[11:16], Tipo: x.Tipo, Monto: x.Monto, Motivo: x.Motivo})
	}
	return t, nil
}

func (k *Caja) Turno() (RTurno, error) {
	uid := k.ses.id()
	if uid == 0 {
		return RTurno{}, ErrSinSesion
	}
	return k.turno(uid)
}

func (k *Caja) AbrirCaja(fondo int64) (RTurno, error) {
	uid := k.ses.id()
	if uid == 0 {
		return RTurno{}, ErrSinSesion
	}
	ahora := time.Now()
	err := k.store.AbrirCaja(&db.Apertura{UsuarioID: uid, Fecha: ahora.Format(dia), Hora: ahora.Format("15:04"), Fondo: fondo})
	if err != nil {
		return RTurno{}, err
	}
	return k.turno(uid)
}

func (k *Caja) MovEfectivo(tipo string, monto int64, motivo string) (RTurno, error) {
	uid := k.ses.id()
	if uid == 0 {
		return RTurno{}, ErrSinSesion
	}
	if err := k.abierta(uid); err != nil {
		return RTurno{}, err
	}
	t, err := k.turno(uid)
	if err != nil {
		return t, err
	}
	if tipo == "salida" && monto > t.EnCaja {
		return t, ErrSinEfectivo
	}
	m := db.MovCaja{UsuarioID: uid, Fecha: time.Now().Format("2006-01-02 15:04:05"), Tipo: tipo, Monto: monto, Motivo: motivo}
	if err := k.store.GuardarMovCaja(&m); err != nil {
		return t, err
	}
	return k.turno(uid)
}
