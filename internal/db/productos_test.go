package db

import (
	"errors"
	"path/filepath"
	"testing"

	"contrex/internal/models"
)

func abrirPrueba(t *testing.T) *Store {
	t.Helper()
	s, err := Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatalf("no se pudo abrir la base de prueba: %v", err)
	}
	t.Cleanup(func() { s.Cerrar() })
	return s
}

func TestCrearYBuscarProducto(t *testing.T) {
	s := abrirPrueba(t)

	coca := models.Producto{
		CodigoBarras: "7501055300075", Nombre: "Coca-Cola 600ml",
		PrecioCentavos: 2200, CostoCentavos: 1500, Stock: 24, StockMinimo: 6,
	}
	if err := s.CrearProducto(&coca); err != nil {
		t.Fatalf("CrearProducto: %v", err)
	}
	if coca.ID == 0 {
		t.Fatal("el producto debería tener un ID después de guardarse")
	}

	encontrado, err := s.ProductoPorCodigo("7501055300075")
	if err != nil {
		t.Fatalf("ProductoPorCodigo: %v", err)
	}
	if encontrado.Nombre != "Coca-Cola 600ml" || encontrado.PrecioCentavos != 2200 {
		t.Errorf("se obtuvo %+v", encontrado)
	}

	resultados, err := s.BuscarProductos("coca")
	if err != nil {
		t.Fatalf("BuscarProductos: %v", err)
	}
	if len(resultados) != 1 {
		t.Errorf("se esperaba 1 resultado, hubo %d", len(resultados))
	}
}

func TestCodigoNoExiste(t *testing.T) {
	s := abrirPrueba(t)
	_, err := s.ProductoPorCodigo("000")
	if !errors.Is(err, ErrProductoNoEncontrado) {
		t.Errorf("se esperaba ErrProductoNoEncontrado, se obtuvo %v", err)
	}
}

func TestCodigoDuplicado(t *testing.T) {
	s := abrirPrueba(t)
	a := models.Producto{CodigoBarras: "111", Nombre: "A", PrecioCentavos: 100}
	b := models.Producto{CodigoBarras: "111", Nombre: "B", PrecioCentavos: 200}

	if err := s.CrearProducto(&a); err != nil {
		t.Fatal(err)
	}
	if err := s.CrearProducto(&b); err == nil {
		t.Error("no se deberían permitir dos productos con el mismo código")
	}
}

func TestStockBajo(t *testing.T) {
	s := abrirPrueba(t)
	poco := models.Producto{CodigoBarras: "1", Nombre: "Poco", PrecioCentavos: 100, Stock: 2, StockMinimo: 5}
	mucho := models.Producto{CodigoBarras: "2", Nombre: "Mucho", PrecioCentavos: 100, Stock: 50, StockMinimo: 5}
	s.CrearProducto(&poco)
	s.CrearProducto(&mucho)

	bajos, err := s.ProductosConStockBajo()
	if err != nil {
		t.Fatal(err)
	}
	if len(bajos) != 1 || bajos[0].Nombre != "Poco" {
		t.Errorf("se esperaba solo 'Poco', se obtuvo %+v", bajos)
	}
}
