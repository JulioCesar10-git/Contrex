package main

import (
	"errors"
	"strings"
	"testing"
)

func TestReimprimir(t *testing.T) {
	k := nuevaCajaPrueba(t)
	k.Escanear("111")
	tk, err := k.Cobrar(5000, "efectivo")
	if err != nil {
		t.Fatal(err)
	}

	c, _ := leerConf(k.store)
	txt, err := textoVenta(k.store, c, tk.ID, "REIMPRESIÓN")
	if err != nil {
		t.Fatal(err)
	}
	for _, debe := range []string{"*** REIMPRESIÓN ***", "$22.00", "$50.00", "$28.00"} {
		if !strings.Contains(txt, debe) {
			t.Errorf("falta %q en\n%s", debe, txt)
		}
	}

	v := &Ventas{store: k.store, ses: k.ses}
	if err := v.Reimprimir(tk.ID); err == nil || !strings.Contains(strings.ToLower(err.Error()), "ajustes") {
		t.Errorf("sin impresora: %v", err)
	}

	k.ses.Guardar(UsrForm{Nombre: "Ana", Usuario: "ana", Clave: "ana123", Rol: "cajero", Activo: true})
	k.ses.Salir()
	if _, err := k.ses.Entrar("ana", "ana123"); err != nil {
		t.Fatal(err)
	}
	if err := k.Reimprimir(tk.ID); !errors.Is(err, ErrNoEsTuyo) {
		t.Errorf("ticket ajeno: %v", err)
	}
	if err := v.Reimprimir(tk.ID); !errors.Is(err, ErrPermiso) {
		t.Errorf("cajero en Ventas: %v", err)
	}
}
