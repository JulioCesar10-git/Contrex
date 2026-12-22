package main

import (
	"errors"
	"testing"
	"time"

	"contrex/internal/db"
)

func TestTurno(t *testing.T) {
	k := nuevaCajaPrueba(t)

	if _, err := k.AbrirCaja(50000); !errors.Is(err, db.ErrYaAbierta) {
		t.Errorf("segunda apertura: %v", err)
	}

	k.Escanear("111")
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); err != nil {
		t.Fatal(err)
	}

	if _, err := k.MovEfectivo("entrada", 20000, "Cambio del banco"); err != nil {
		t.Fatal(err)
	}
	tu, err := k.MovEfectivo("salida", 3000, "Pago del gas")
	if err != nil {
		t.Fatal(err)
	}

	if !tu.Abierta || tu.EnCaja != 21400 || len(tu.Movs) != 2 || tu.Movs[1].Motivo != "Pago del gas" {
		t.Errorf("turno: %+v", tu)
	}

	if _, err := k.MovEfectivo("salida", 100000, "Retiro"); !errors.Is(err, ErrSinEfectivo) {
		t.Errorf("salida de más: %v", err)
	}
	if _, err := k.MovEfectivo("entrada", 100, "  "); !errors.Is(err, db.ErrMovMotivo) {
		t.Errorf("sin motivo: %v", err)
	}

	r := &Reportes{store: k.store, ses: k.ses}
	hoy := time.Now().Format(dia)
	m, err := r.Movimientos(k.ses.id(), hoy)
	if err != nil || m.Entradas != 20000 || m.Salidas != 3000 || m.Abrio == "" || len(m.Movs) != 2 {
		t.Errorf("movimientos del corte: %+v %v", m, err)
	}

	c, err := r.GuardarCorte(RCorteForm{UsuarioID: k.ses.id(), Fecha: hoy, Fondo: 99999, Contado: 21000})
	if err != nil {
		t.Fatal(err)
	}
	if c.Fondo != 0 || c.Diferencia != -400 || c.Entradas != 20000 || c.Salidas != 3000 {
		t.Errorf("corte: %+v", c)
	}
}

func TestNoCobraSinAbrir(t *testing.T) {
	k := nuevaCajaPrueba(t)

	if _, err := k.ses.Guardar(UsrForm{Nombre: "Ana", Usuario: "ana", Clave: "ana123", Rol: "cajero", Activo: true}); err != nil {
		t.Fatal(err)
	}
	k.ses.Salir()
	if _, err := k.ses.Entrar("ana", "ana123"); err != nil {
		t.Fatal(err)
	}
	if tu, _ := k.Turno(); tu.Abierta {
		t.Error("Ana todavía no abre su caja")
	}
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); !errors.Is(err, ErrCajaCerrada) {
		t.Errorf("cobró sin abrir caja: %v", err)
	}
}
