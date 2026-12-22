package main

import (
	"errors"
	"path/filepath"
	"testing"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

// nuevaCajaPrueba abre una base temporal con un producto
func nuevaCajaPrueba(t *testing.T) *Caja {
	t.Helper()
	store, err := db.Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Cerrar() })

	p := models.Producto{CodigoBarras: "111", Nombre: "Coca-Cola", PrecioCentavos: 2200, Stock: 3}
	if err := store.CrearProducto(&p); err != nil {
		t.Fatal(err)
	}
	ses := NuevaSesion(store)
	if _, err := ses.Configurar("Admin", "admin", "admin123"); err != nil { // entra el admin
		t.Fatal(err)
	}
	k := NuevaCaja(store, ses)
	if _, err := k.AbrirCaja(0); err != nil { // la caja empieza abierta, sin fondo
		t.Fatal(err)
	}
	return k
}

func TestCajaVentaCompleta(t *testing.T) {
	k := nuevaCajaPrueba(t)

	k.Escanear("111")
	e, err := k.Escanear("111")
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Items) != 1 || e.Items[0].Cant != 2 || e.Total != 4400 {
		t.Fatalf("estado incorrecto: %+v", e)
	}

	tk, err := k.Cobrar(5000, "efectivo")
	if err != nil {
		t.Fatal(err)
	}
	if tk.ID == 0 || tk.Cambio != 600 {
		t.Errorf("ticket incorrecto: %+v", tk)
	}
	if v := k.Ver(); len(v.Items) != 0 {
		t.Error("después de cobrar, el carrito debe quedar vacío")
	}
}

func TestCajaErrores(t *testing.T) {
	k := nuevaCajaPrueba(t)

	if _, err := k.Escanear("999"); !errors.Is(err, db.ErrProductoNoEncontrado) {
		t.Errorf("código inexistente: se obtuvo %v", err)
	}

	k.Escanear("111")
	k.Escanear("111")
	k.Escanear("111")
	if _, err := k.Escanear("111"); !errors.Is(err, services.ErrSinStock) { // la 4a no hay
		t.Errorf("sin stock: se obtuvo %v", err)
	}

	if _, err := k.Cobrar(100, "efectivo"); !errors.Is(err, services.ErrPago) {
		t.Errorf("pago insuficiente: se obtuvo %v", err)
	}

	e := k.Cancelar()
	if e.Items == nil || len(e.Items) != 0 {
		t.Error("Cancelar debe dejar una lista vacía (no nil)")
	}
}

func TestCajaAgregarPorID(t *testing.T) {
	k := nuevaCajaPrueba(t)

	p, err := k.store.ProductoPorCodigo("111")
	if err != nil {
		t.Fatal(err)
	}
	e, err := k.Agregar(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Items) != 1 || e.Items[0].Nombre != "Coca-Cola" {
		t.Errorf("estado incorrecto: %+v", e)
	}

	if _, err := k.Agregar(999); !errors.Is(err, db.ErrProductoNoEncontrado) {
		t.Errorf("ID inexistente: se obtuvo %v", err)
	}
}

func TestCajaSinSesion(t *testing.T) {
	k := nuevaCajaPrueba(t)
	k.ses.Salir()

	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); !errors.Is(err, ErrSinSesion) {
		t.Errorf("sin sesión no se debe poder cobrar: %v", err)
	}
}
