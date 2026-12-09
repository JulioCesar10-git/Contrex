package services

import (
	"errors"
	"testing"

	"contrex/internal/models"
)

// falso es un Guardador de mentiras: no usa base de datos,
// solo recuerda la venta que le pasaron (o regresa el error que le pidamos).
type falso struct {
	venta *models.Venta
	err   error
}

func (f *falso) GuardarVenta(v *models.Venta) error {
	if f.err != nil {
		return f.err
	}
	v.ID = 1
	f.venta = v
	return nil
}

// carritoLleno arma un carrito con 2 cocas y 1 pan = $92.50
func carritoLleno(t *testing.T) *Carrito {
	t.Helper()
	c := &Carrito{}
	if err := c.Agregar(coca, 2); err != nil {
		t.Fatal(err)
	}
	if err := c.Agregar(pan, 1); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCobrarEfectivo(t *testing.T) {
	g := &falso{}
	c := carritoLleno(t)

	v, err := Cobrar(g, c, 7, models.PagoEfectivo, 10000) // paga con $100
	if err != nil {
		t.Fatal(err)
	}

	if v.ID != 1 || g.venta == nil {
		t.Fatal("la venta debería haberse guardado")
	}
	if v.TotalCentavos != 9250 || v.PagadoCentavos != 10000 || v.CambioCentavos != 750 {
		t.Errorf("montos incorrectos: total=%d pagado=%d cambio=%d",
			v.TotalCentavos, v.PagadoCentavos, v.CambioCentavos)
	}
	if v.UsuarioID != 7 || len(v.Detalles) != 2 {
		t.Errorf("usuario=%d renglones=%d", v.UsuarioID, len(v.Detalles))
	}
	if d := v.Detalles[0]; d.ProductoID != coca.ID || d.Cantidad != 2 || d.SubtotalCentavos != 4400 {
		t.Errorf("primer renglón incorrecto: %+v", d)
	}
	if !c.Vacio() {
		t.Error("después de cobrar, el carrito debería quedar vacío")
	}
}

func TestCobrarTarjeta(t *testing.T) {
	v, err := Cobrar(&falso{}, carritoLleno(t), 1, models.PagoTarjeta, 0)
	if err != nil {
		t.Fatal(err)
	}
	if v.PagadoCentavos != 9250 || v.CambioCentavos != 0 {
		t.Errorf("con tarjeta se cobra exacto: pagado=%d cambio=%d", v.PagadoCentavos, v.CambioCentavos)
	}
}

func TestCobrarNoAlcanza(t *testing.T) {
	g := &falso{}
	c := carritoLleno(t)

	_, err := Cobrar(g, c, 1, models.PagoEfectivo, 5000) // $50 no alcanza
	if !errors.Is(err, ErrPago) {
		t.Fatalf("se esperaba ErrPago, se obtuvo %v", err)
	}
	if g.venta != nil {
		t.Error("no debería guardarse nada si el pago no alcanza")
	}
	if c.Vacio() {
		t.Error("el carrito debe quedar igual para poder corregir")
	}
}

func TestCobrarVacio(t *testing.T) {
	_, err := Cobrar(&falso{}, &Carrito{}, 1, models.PagoEfectivo, 10000)
	if !errors.Is(err, ErrVacio) {
		t.Errorf("se esperaba ErrVacio, se obtuvo %v", err)
	}
}

func TestCobrarMetodoInvalido(t *testing.T) {
	_, err := Cobrar(&falso{}, carritoLleno(t), 1, "vales", 10000)
	if !errors.Is(err, ErrMetodo) {
		t.Errorf("se esperaba ErrMetodo, se obtuvo %v", err)
	}
}

func TestCobrarFallaAlGuardar(t *testing.T) {
	falla := errors.New("se fue la luz")
	c := carritoLleno(t)

	_, err := Cobrar(&falso{err: falla}, c, 1, models.PagoEfectivo, 10000)
	if !errors.Is(err, falla) {
		t.Fatalf("se esperaba el error de guardado, se obtuvo %v", err)
	}
	if c.Vacio() {
		t.Error("si no se guardó, el carrito no debe vaciarse")
	}
}
