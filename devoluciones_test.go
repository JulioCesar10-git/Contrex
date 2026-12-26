package main

import (
	"errors"
	"testing"

	"contrex/internal/db"
)

func TestDevolucion(t *testing.T) {
	k := nuevaCajaPrueba(t)
	k.Escanear("111")
	k.Escanear("111")
	tk, err := k.Cobrar(5000, "efectivo")
	if err != nil {
		t.Fatal(err)
	}

	v, err := k.BuscarVenta(tk.ID)
	if err != nil || len(v.Lineas) != 1 || v.Lineas[0].Vendida != 2 {
		t.Fatalf("buscar: %+v %v", v, err)
	}
	pid := v.Lineas[0].ProductoID
	antes, _ := k.store.ProductoPorID(pid)

	if _, err := k.Devolver(RDevForm{VentaID: tk.ID, Items: []RItemDev{{pid, 1}}}); !errors.Is(err, db.ErrDevMotivo) {
		t.Errorf("sin motivo: %v", err)
	}
	if _, err := k.Devolver(RDevForm{VentaID: tk.ID, Items: []RItemDev{{pid, 3}}, Motivo: "x"}); err == nil {
		t.Error("devolvió más de lo vendido")
	}

	r, err := k.Devolver(RDevForm{VentaID: tk.ID, Items: []RItemDev{{pid, 1}}, Motivo: "Caducado"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 2200 || r.Metodo != "efectivo" {
		t.Errorf("devolución: %+v", r)
	}
	desp, _ := k.store.ProductoPorID(pid)
	if desp.Stock != antes.Stock+1 {
		t.Errorf("stock: antes %d, después %d", antes.Stock, desp.Stock)
	}
	tu, _ := k.Turno()
	if tu.EnCaja != 2200 || tu.Salidas != 2200 || len(tu.Movs) != 1 || tu.Movs[0].Motivo != "Devolución ticket #1" {
		t.Errorf("caja: %+v", tu)
	}

	v, _ = k.BuscarVenta(tk.ID)
	if len(v.Lineas) != 1 || v.Lineas[0].Devuelta != 1 {
		t.Errorf("devuelta: %+v", v.Lineas[0])
	}
	if _, err := k.Devolver(RDevForm{VentaID: tk.ID, Items: []RItemDev{{pid, 2}}, Motivo: "x"}); err == nil {
		t.Error("devolvió de más en la segunda devolución")
	}

	ven := &Ventas{store: k.store, ses: k.ses}
	if err := ven.Cancelar(tk.ID); !errors.Is(err, ErrConDevolucion) {
		t.Errorf("cancelar con devoluciones: %v", err)
	}
}

func TestDevolucionCajero(t *testing.T) {
	k := nuevaCajaPrueba(t)
	k.Escanear("111")
	tk, err := k.Cobrar(2200, "tarjeta")
	if err != nil {
		t.Fatal(err)
	}
	v, err := k.BuscarVenta(tk.ID)
	if err != nil || len(v.Lineas) == 0 {
		t.Fatalf("buscar: %+v %v", v, err)
	}
	pid := v.Lineas[0].ProductoID

	if _, err := k.ses.Guardar(UsrForm{Nombre: "Ana", Usuario: "ana", Clave: "ana123", Rol: "cajero", Activo: true}); err != nil {
		t.Fatal(err)
	}
	k.ses.Salir()
	if _, err := k.ses.Entrar("ana", "ana123"); err != nil {
		t.Fatal(err)
	}
	f := RDevForm{VentaID: tk.ID, Items: []RItemDev{{pid, 1}}, Motivo: "No le gustó"}

	if _, err := k.Devolver(f); !errors.Is(err, ErrAutoriza) {
		t.Errorf("sin autorizar: %v", err)
	}

	f.AdmUsuario, f.AdmClave = "admin", "admin123"
	r, err := k.Devolver(f)
	if err != nil {
		t.Fatal(err)
	}
	if r.Metodo != "tarjeta" || r.Total != 2200 {
		t.Errorf("devolución con tarjeta: %+v", r)
	}
}
