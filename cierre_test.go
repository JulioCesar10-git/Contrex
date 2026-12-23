package main

import (
	"errors"
	"testing"
)

func TestCierreDelCajero(t *testing.T) {
	k := nuevaCajaPrueba(t)

	k.Escanear("111")
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); err != nil {
		t.Fatal(err)
	}
	if _, err := k.MovEfectivo("salida", 400, "Bolsas"); err != nil {
		t.Fatal(err)
	}

	mc, err := k.MiCorte()
	if err != nil || !mc.Abierta || mc.Hecho || mc.Tickets != 1 || mc.Corte.Efectivo != 0 {
		t.Fatalf("antes del corte: %+v %v", mc, err)
	}

	c, err := k.CerrarCaja(4000, "Todo bien")
	if err != nil {
		t.Fatal(err)
	}
	if c.Diferencia != 0 || c.Salidas != 400 || c.Cajero == "" {
		t.Errorf("corte: %+v", c)
	}

	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); !errors.Is(err, ErrCajaCortada) {
		t.Errorf("cobró después del corte: %v", err)
	}
	if _, err := k.MovEfectivo("entrada", 100, "Cambio"); !errors.Is(err, ErrCajaCortada) {
		t.Errorf("movimiento después del corte: %v", err)
	}
	if _, err := k.CerrarCaja(4000, ""); !errors.Is(err, ErrCajaCortada) {
		t.Errorf("segundo corte: %v", err)
	}
	if tu, _ := k.Turno(); !tu.Cerrada {
		t.Error("el turno debe decir que la caja está cerrada")
	}

	mc, _ = k.MiCorte()
	if !mc.Hecho || mc.Corte.Contado != 4000 {
		t.Errorf("después del corte: %+v", mc)
	}
}

func TestCierreSinAbrir(t *testing.T) {
	k := nuevaCajaPrueba(t)
	k.ses.Guardar(UsrForm{Nombre: "Ana", Usuario: "ana", Clave: "ana123", Rol: "cajero", Activo: true})
	k.ses.Salir()
	if _, err := k.ses.Entrar("ana", "ana123"); err != nil {
		t.Fatal(err)
	}
	if mc, _ := k.MiCorte(); mc.Abierta {
		t.Error("Ana no ha abierto caja")
	}
	if _, err := k.CerrarCaja(0, ""); err == nil {
		t.Error("no debe cerrar una caja que no abrió")
	}
}
