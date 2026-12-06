package models

import "testing"

func TestFormatoPesos(t *testing.T) {

	casos := []struct {
		centavos int64
		esperado string
	}{
		{0, "$0.00"},
		{5, "$0.05"},
		{2550, "$25.50"},
		{100000, "$1,000.00"},
		{123456789, "$1,234,567.89"},
		{-1999, "-$19.99"},
	}

	for _, c := range casos {
		obtenido := FormatoPesos(c.centavos)
		if obtenido != c.esperado {
			t.Errorf("FormatoPesos(%d) = %q, se esperaba %q", c.centavos, obtenido, c.esperado)
		}
	}
}

func TestValidarProducto(t *testing.T) {
	bueno := Producto{CodigoBarras: "750100", Nombre: "Coca-Cola 600ml", PrecioCentavos: 2200}
	if err := bueno.Validar(); err != nil {
		t.Errorf("un producto correcto no debería dar error, dio: %v", err)
	}

	sinNombre := Producto{CodigoBarras: "750100", PrecioCentavos: 2200}
	if err := sinNombre.Validar(); err == nil {
		t.Error("un producto sin nombre debería dar error")
	}

	precioNegativo := Producto{CodigoBarras: "750100", Nombre: "X", PrecioCentavos: -1}
	if err := precioNegativo.Validar(); err == nil {
		t.Error("un precio negativo debería dar error")
	}
}

func TestStockBajo(t *testing.T) {
	p := Producto{Stock: 3, StockMinimo: 5}
	if !p.StockBajo() {
		t.Error("3 piezas con mínimo de 5 debería ser stock bajo")
	}
	p.Stock = 10
	if p.StockBajo() {
		t.Error("10 piezas con mínimo de 5 no debería ser stock bajo")
	}
}
