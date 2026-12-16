package db

import (
	"errors"
	"testing"

	"contrex/internal/models"
)

func TestProveedores(t *testing.T) {
	s := abrirPrueba(t)

	bim := Proveedor{Nombre: "Grupo Bimbo", Tipo: "Panadería", Telefono: "5552686600", CP: "90100", Colonia: "Ocotlan"}
	coca := Proveedor{Nombre: "Arca Continental", Tipo: "Bebidas"}
	if err := s.CrearProveedor(&bim); err != nil {
		t.Fatal(err)
	}
	if err := s.CrearProveedor(&coca); err != nil {
		t.Fatal(err)
	}

	pan := models.Producto{CodigoBarras: "1", Nombre: "Pan", PrecioCentavos: 5000, Stock: 2, StockMinimo: 5, ProveedorID: bim.ID}
	gall := models.Producto{CodigoBarras: "2", Nombre: "Galletas", PrecioCentavos: 1800, Stock: 30, StockMinimo: 5, ProveedorID: bim.ID}
	sin := models.Producto{CodigoBarras: "3", Nombre: "Jabón", PrecioCentavos: 2600, Stock: 9}
	for _, p := range []*models.Producto{&pan, &gall, &sin} {
		if err := s.CrearProducto(p); err != nil {
			t.Fatal(err)
		}
	}

	ps, err := s.Proveedores()
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || ps[0].Nombre != "Arca Continental" || ps[0].Productos != 0 {
		t.Fatalf("lista incorrecta: %+v", ps)
	}
	if ps[1].Productos != 2 || ps[1].Bajos != 1 || ps[1].Colonia != "Ocotlan" {
		t.Errorf("Bimbo debería tener 2 productos y 1 por resurtir: %+v", ps[1])
	}

	j, _ := s.ProductoPorCodigo("3")
	if j.ProveedorID != 0 {
		t.Errorf("sin proveedor debe ser 0, es %d", j.ProveedorID)
	}

	bim.Telefono = "5550000000"
	if err := s.ActualizarProveedor(bim); err != nil {
		t.Fatal(err)
	}

	if err := s.BorrarProveedor(bim.ID); err != nil {
		t.Fatal(err)
	}
	p, _ := s.ProductoPorCodigo("1")
	if p.ProveedorID != 0 {
		t.Errorf("el pan debería quedar sin proveedor, tiene %d", p.ProveedorID)
	}
	if err := s.BorrarProveedor(bim.ID); !errors.Is(err, ErrNoProveedor) {
		t.Errorf("borrar dos veces: %v", err)
	}
	if err := s.CrearProveedor(&Proveedor{Nombre: "  "}); err == nil {
		t.Error("un proveedor sin nombre debería dar error")
	}
}
