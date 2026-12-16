package main

import (
	"errors"
	"os"
	"testing"
	"time"

	"contrex/internal/db"
)

func TestReportesServicio(t *testing.T) {
	k := nuevaCajaPrueba(t)
	r := &Reportes{store: k.store, ses: k.ses}

	k.Escanear("111")
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); err != nil {
		t.Fatal(err)
	}
	hoy := time.Now().Format(dia)

	a, err := r.Analisis(hoy, hoy)
	if err != nil {
		t.Fatal(err)
	}
	if a.Total != 4400 || a.Tickets != 1 || a.Piezas != 2 || a.Efectivo != 4400 || len(a.Horas) != 24 {
		t.Errorf("análisis: %+v", a)
	}
	if len(a.Dormidos) != 0 {
		t.Errorf("dormidos: %+v", a.Dormidos)
	}

	for _, f := range []string{"word", "pdf", "excel"} {
		ruta, err := r.Exportar(hoy, hoy, f)
		if err != nil {
			t.Fatalf("exportar %s: %v", f, err)
		}
		os.Remove(ruta)
	}

	yo := k.ses.id()
	m, _ := r.Movimientos(yo, hoy)
	if m.Efectivo != 4400 {
		t.Errorf("movimientos: %+v", m)
	}
	c, err := r.GuardarCorte(RCorteForm{UsuarioID: yo, Fecha: hoy, Fondo: 10000, Contado: 15000})
	if err != nil {
		t.Fatal(err)
	}
	if c.Diferencia != 600 {
		t.Errorf("diferencia: %d", c.Diferencia)
	}
	if _, err := r.GuardarCorte(RCorteForm{UsuarioID: yo, Fecha: hoy}); !errors.Is(err, db.ErrCorteExiste) {
		t.Errorf("corte repetido: %v", err)
	}
	cs, _ := r.Cortes()
	if len(cs) != 1 {
		t.Errorf("historial: %+v", cs)
	}
}
