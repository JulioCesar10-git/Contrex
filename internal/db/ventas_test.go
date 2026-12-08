package db

import (
	"errors"
	"testing"
	"time"

	"contrex/internal/models"
)

func nuevoUsuario(t *testing.T, s *Store) int64 {
	t.Helper()
	res, err := s.conn.Exec(`INSERT INTO usuarios (nombre, usuario, password_hash, rol)
		VALUES ('Cajero Prueba', 'cajero1', 'x', 'cajero')`)
	if err != nil {
		t.Fatalf("No se pudo crear el usuario: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func nuevoProd(t *testing.T, s *Store, cod, nom string, precio, stock int64) models.Producto {
	t.Helper()
	p := models.Producto{CodigoBarras: cod, Nombre: nom, PrecioCentavos: precio, Stock: stock}
	if err := s.CrearProducto(&p); err != nil {
		t.Fatalf("No se pudo crear %s: %v", nom, err)
	}
	return p
}

func renglon(p models.Producto, cant int64) models.DetalleVenta {
	return models.DetalleVenta{
		ProductoID:             p.ID,
		Cantidad:               cant,
		PrecioUnitarioCentavos: p.PrecioCentavos,
		SubtotalCentavos:       p.PrecioCentavos * cant,
	}
}

func TestGuardarVenta(t *testing.T) {
	s := abrirPrueba(t)
	uid := nuevoUsuario(t, s)
	coca := nuevoProd(t, s, "111", "Coca-Cola", 2200, 10)
	pan := nuevoProd(t, s, "222", "Pan", 4850, 5)

	v := models.Venta{
		UsuarioID:      uid,
		TotalCentavos:  9250,
		PagadoCentavos: 10000,
		CambioCentavos: 750,
		MetodoPago:     models.PagoEfectivo,
		Detalles:       []models.DetalleVenta{renglon(coca, 2), renglon(pan, 1)},
	}
	if err := s.GuardarVenta(&v); err != nil {
		t.Fatalf("GuardarVenta: %v", err)
	}
	if v.ID == 0 || v.Detalles[0].ID == 0 {
		t.Error("la venta y sus renglones deberían tener ID")
	}

	c, _ := s.ProductoPorCodigo("111")
	p, _ := s.ProductoPorCodigo("222")
	if c.Stock != 8 || p.Stock != 4 {
		t.Errorf("stock: coca=%d (esperado 8), pan=%d (esperado 4)", c.Stock, p.Stock)
	}

	leida, err := s.Venta(v.ID)
	if err != nil {
		t.Fatalf("Venta: %v", err)
	}
	if leida.TotalCentavos != 9250 || len(leida.Detalles) != 2 || leida.MetodoPago != models.PagoEfectivo {
		t.Errorf("venta leída incorrecta: %+v", leida)
	}
	if !leida.Fecha.Equal(v.Fecha.Truncate(time.Second)) {
		t.Errorf("fecha: se guardó %v y se leyó %v", v.Fecha, leida.Fecha)
	}
}

func TestVentaSinStockNoGuardaNada(t *testing.T) {
	s := abrirPrueba(t)
	uid := nuevoUsuario(t, s)
	coca := nuevoProd(t, s, "111", "Coca-Cola", 2200, 10)
	pan := nuevoProd(t, s, "222", "Pan", 4850, 1) // solo hay 1 pan

	v := models.Venta{
		UsuarioID:      uid,
		TotalCentavos:  18950,
		PagadoCentavos: 20000,
		CambioCentavos: 1050,
		MetodoPago:     models.PagoEfectivo,
		Detalles:       []models.DetalleVenta{renglon(coca, 2), renglon(pan, 3)},
	}

	err := s.GuardarVenta(&v)
	if !errors.Is(err, ErrSinStock) {
		t.Fatalf("se esperaba ErrSinStock, se obtuvo %v", err)
	}

	c, _ := s.ProductoPorCodigo("111")
	if c.Stock != 10 {
		t.Errorf("el stock de coca debería seguir en 10, quedó en %d", c.Stock)
	}

	var n int
	s.conn.QueryRow(`SELECT COUNT(*) FROM ventas`).Scan(&n)
	if n != 0 {
		t.Errorf("no debería haber ventas guardadas, hay %d", n)
	}
}

func TestVentaVacia(t *testing.T) {
	s := abrirPrueba(t)
	v := models.Venta{UsuarioID: nuevoUsuario(t, s), MetodoPago: models.PagoEfectivo}
	if err := s.GuardarVenta(&v); !errors.Is(err, ErrVacia) {
		t.Errorf("se esperaba ErrVacia, se obtuvo %v", err)
	}
}

func TestVentaNoExiste(t *testing.T) {
	s := abrirPrueba(t)
	if _, err := s.Venta(999); !errors.Is(err, ErrNoVenta) {
		t.Errorf("se esperaba ErrNoVenta, se obtuvo %v", err)
	}
}
