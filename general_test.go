package main

import (
	"errors"
	"testing"
	"time"
)

func TestGeneralVentaDeHoy(t *testing.T) {
	k := nuevaCajaPrueba(t)
	g := &General{store: k.store, ses: k.ses}

	k.Escanear("111")
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); err != nil {
		t.Fatal(err)
	}

	r, err := g.Hoy()
	if err != nil {
		t.Fatal(err)
	}
	if r.Ventas != 4400 || r.Tickets != 1 || r.Piezas != 2 {
		t.Errorf("resumen de hoy incorrecto: %+v", r)
	}

	m, err := g.Meses(time.Now().Year())
	if err != nil || len(m) != 12 {
		t.Fatalf("meses: %v %v", m, err)
	}
	if m[time.Now().Month()-1] != 4400 {
		t.Errorf("ganancia del mes: %v", m)
	}

	top, _ := g.Top()
	if len(top) != 1 || top[0].Nombre != "Coca-Cola" {
		t.Errorf("top: %+v", top)
	}
}

func TestGeneralTareas(t *testing.T) {
	k := nuevaCajaPrueba(t)
	g := &General{store: k.store, ses: k.ses}

	tr, err := g.AgregarTarea("Pedir refrescos", "2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.MarcarTarea(tr.ID, true); err != nil {
		t.Fatal(err)
	}
	ts, _ := g.Tareas()
	if len(ts) != 1 || !ts[0].Hecha {
		t.Errorf("tareas: %+v", ts)
	}
}

func TestGeneralSoloAdmin(t *testing.T) {
	k := nuevaCajaPrueba(t)
	g := &General{store: k.store, ses: k.ses}
	k.ses.Salir()

	if _, err := g.Hoy(); !errors.Is(err, ErrPermiso) {
		t.Errorf("sin sesión no debe ver el resumen: %v", err)
	}
	if _, err := g.AgregarTarea("x", "2026-12-20"); !errors.Is(err, ErrPermiso) {
		t.Errorf("sin sesión no debe crear tareas: %v", err)
	}
}
