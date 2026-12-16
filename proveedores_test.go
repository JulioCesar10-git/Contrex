package main

import (
	"errors"
	"testing"

	"contrex/internal/cp"
)

func TestProveedoresServicio(t *testing.T) {
	k := nuevaCajaPrueba(t)
	v := &Proveedores{store: k.store, ses: k.ses}
	inv := &Inventario{store: k.store, ses: k.ses}

	p, err := v.Guardar(Prov{Nombre: "Grupo Bimbo", Tipo: "Panadería", Telefono: "555 268-6600", CP: "90100"})
	if err != nil {
		t.Fatal(err)
	}
	if p.ID == 0 || p.Telefono != "5552686600" {
		t.Errorf("proveedor: %+v", p)
	}

	if _, err := inv.Guardar(Prod{Codigo: "9", Nombre: "Pan", Precio: 5000, Stock: 1, Minimo: 3, Proveedor: p.ID}); err != nil {
		t.Fatal(err)
	}
	ls, _ := v.Lista()
	if len(ls) != 1 || ls[0].Productos != 1 || ls[0].Bajos != 1 {
		t.Errorf("lista: %+v", ls)
	}

	if _, err := v.Guardar(Prov{Nombre: "X", CP: "123"}); !errors.Is(err, cp.ErrCP) {
		t.Errorf("CP corto: %v", err)
	}
	if _, err := v.Guardar(Prov{Nombre: "X", Telefono: "12"}); !errors.Is(err, ErrTelefono) {
		t.Errorf("teléfono corto: %v", err)
	}
	if err := v.Borrar(p.ID); err != nil {
		t.Fatal(err)
	}
}
