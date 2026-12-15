package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestVentasPeriodoYExportar(t *testing.T) {
	k := nuevaCajaPrueba(t)
	v := &Ventas{store: k.store, ses: k.ses}

	k.Escanear("111")
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); err != nil {
		t.Fatal(err)
	}

	hoy := time.Now().Format(dia)
	ms, err := v.Meses()
	if err != nil || len(ms) != 1 || !strings.HasPrefix(ms[0].Nombre, "VENTAS_") {
		t.Fatalf("meses: %+v %v", ms, err)
	}

	p, err := v.Periodo(hoy, hoy)
	if err != nil {
		t.Fatal(err)
	}
	if p.NTickets != 1 || p.Total != 4400 || p.Efectivo != 4400 || len(p.Productos) != 1 {
		t.Errorf("periodo incorrecto: %+v", p)
	}

	d, err := v.Ticket(p.Tickets[0].ID)
	if err != nil || len(d.Lineas) != 1 || d.Lineas[0].Nombre != "Coca-Cola" || d.Cambio != 600 {
		t.Errorf("detalle: %+v %v", d, err)
	}

	for _, f := range []string{"word", "pdf", "excel"} {
		ruta, err := v.Exportar(hoy, hoy, f)
		if err != nil {
			t.Fatalf("exportar %s: %v", f, err)
		}
		if info, err := os.Stat(ruta); err != nil || info.Size() == 0 {
			t.Errorf("no se creó %s", ruta)
		}
		os.Remove(ruta)
	}

	if _, err := v.Periodo("2026-12-31", "2026-12-01"); !errors.Is(err, ErrRango) {
		t.Errorf("fechas al revés: %v", err)
	}
	if _, err := v.Exportar(hoy, hoy, "txt"); !errors.Is(err, ErrFormato) {
		t.Errorf("formato inválido: %v", err)
	}
}
