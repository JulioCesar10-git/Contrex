package services

import (
	"errors"
	"testing"

	"contrex/internal/models"
)

// Productos de prueba que usan todas las pruebas.
var (
	coca = models.Producto{ID: 1, Nombre: "Coca-Cola 600ml", PrecioCentavos: 2200, Stock: 10}
	pan  = models.Producto{ID: 2, Nombre: "Pan Blanco", PrecioCentavos: 4850, Stock: 2}
)

func TestAgregarYTotal(t *testing.T) {
	var c Carrito // el "valor cero" ya es un carrito vacío listo para usar

	if err := c.Agregar(coca, 2); err != nil {
		t.Fatal(err)
	}
	if err := c.Agregar(pan, 1); err != nil {
		t.Fatal(err)
	}

	// 2 x 22.00 + 1 x 48.50 = 92.50
	if got := c.Total(); got != 9250 {
		t.Errorf("Total = %d, se esperaba 9250", got)
	}
	if got := c.Piezas(); got != 3 {
		t.Errorf("Piezas = %d, se esperaba 3", got)
	}
}

func TestAgregarMismoProductoSuma(t *testing.T) {
	var c Carrito
	c.Agregar(coca, 1)
	c.Agregar(coca, 2)

	items := c.Items()
	if len(items) != 1 {
		t.Fatalf("debería haber 1 renglón, hay %d", len(items))
	}
	if items[0].Cant != 3 {
		t.Errorf("Cant = %d, se esperaba 3", items[0].Cant)
	}
}

func TestSinStock(t *testing.T) {
	var c Carrito

	if err := c.Agregar(pan, 3); !errors.Is(err, ErrSinStock) {
		t.Errorf("3 panes con stock 2: se esperaba ErrSinStock, se obtuvo %v", err)
	}

	// También al ir sumando poco a poco.
	c.Agregar(pan, 2)
	if err := c.Agregar(pan, 1); !errors.Is(err, ErrSinStock) {
		t.Errorf("pasarse del stock sumando: se esperaba ErrSinStock, se obtuvo %v", err)
	}
}

func TestCantidadInvalida(t *testing.T) {
	var c Carrito
	for _, cant := range []int64{0, -1} {
		if err := c.Agregar(coca, cant); !errors.Is(err, ErrCant) {
			t.Errorf("Agregar(%d): se esperaba ErrCant, se obtuvo %v", cant, err)
		}
	}
}

func TestCambiarYQuitar(t *testing.T) {
	var c Carrito
	c.Agregar(coca, 1)
	c.Agregar(pan, 1)

	if err := c.Cambiar(coca.ID, 5); err != nil {
		t.Fatal(err)
	}
	if err := c.Quitar(pan.ID); err != nil {
		t.Fatal(err)
	}

	// Solo quedan 5 cocas: 5 x 22.00 = 110.00
	if got := c.Total(); got != 11000 {
		t.Errorf("Total = %d, se esperaba 11000", got)
	}
	if err := c.Quitar(pan.ID); !errors.Is(err, ErrNoEsta) {
		t.Errorf("quitar algo que no está: se esperaba ErrNoEsta, se obtuvo %v", err)
	}
}

func TestItemsEsCopia(t *testing.T) {
	var c Carrito
	c.Agregar(coca, 1)

	items := c.Items()
	items[0].Cant = 99 // cambiamos la copia...

	if c.Piezas() != 1 { // ...y el carrito no debe cambiar
		t.Error("modificar Items() no debería cambiar el carrito")
	}
}

func TestVaciar(t *testing.T) {
	var c Carrito
	c.Agregar(coca, 1)
	c.Vaciar()
	if !c.Vacio() || c.Total() != 0 {
		t.Error("el carrito debería quedar vacío")
	}
}

func TestCambio(t *testing.T) {
	casos := []struct {
		total, pagado, cambio int64
		err                   error
	}{
		{9250, 10000, 750, nil},  // paga con 100, cambio 7.50
		{9250, 9250, 0, nil},     // pago exacto
		{9250, 5000, 0, ErrPago}, // no alcanza
	}

	for _, cs := range casos {
		got, err := Cambio(cs.total, cs.pagado)
		if !errors.Is(err, cs.err) || got != cs.cambio {
			t.Errorf("Cambio(%d, %d) = %d, %v; se esperaba %d, %v",
				cs.total, cs.pagado, got, err, cs.cambio, cs.err)
		}
	}
}
