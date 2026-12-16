package db

import (
	"errors"
	"testing"

	"contrex/internal/models"
)

func TestAnalisis(t *testing.T) {
	s := abrirPrueba(t)
	uid := nuevoUsuario(t, s)

	coca := models.Producto{CodigoBarras: "1", Nombre: "Coca", Categoria: "Bebidas", PrecioCentavos: 2200, CostoCentavos: 1500, Stock: 50}
	pan := models.Producto{CodigoBarras: "2", Nombre: "Pan", PrecioCentavos: 5000, CostoCentavos: 4000, Stock: 50}
	jabon := models.Producto{CodigoBarras: "3", Nombre: "Jabón", Categoria: "Limpieza", PrecioCentavos: 2600, CostoCentavos: 2000, Stock: 10}
	for _, p := range []*models.Producto{&coca, &pan, &jabon} {
		s.CrearProducto(p)
	}

	venderEn(t, s, uid, "2026-12-01 09:15:00", coca, 2)
	venderEn(t, s, uid, "2026-12-01 18:40:00", pan, 1)
	venderEn(t, s, uid, "2026-12-02 18:05:00", coca, 1)

	dias, _ := s.VentasPorDia("2026-12-01", "2026-12-31")
	if len(dias) != 2 || dias[0].Tickets != 2 || dias[0].Total != 9400 {
		t.Errorf("por día: %+v", dias)
	}

	horas, _ := s.VentasPorHora("2026-12-01", "2026-12-31")
	if len(horas) != 24 || horas[18].Tickets != 2 || horas[9].Tickets != 1 || horas[12].Tickets != 0 {
		t.Errorf("por hora: 9h=%+v 18h=%+v", horas[9], horas[18])
	}

	cats, _ := s.VentasPorCategoria("2026-12-01", "2026-12-31")
	// Bebidas 66.00 > Otros (pan) 50.00
	if len(cats) != 2 || cats[0].Nombre != "Bebidas" || cats[1].Nombre != "Otros" || cats[0].Piezas != 3 {
		t.Errorf("por categoría: %+v", cats)
	}

	cajs, _ := s.VentasPorCajero("2026-12-01", "2026-12-31")
	if len(cajs) != 1 || cajs[0].Nombre != "Cajero Prueba" || cajs[0].Tickets != 3 {
		t.Errorf("por cajero: %+v", cajs)
	}

	dorm, _ := s.Dormidos("2026-12-01", "2026-12-31")
	if len(dorm) != 1 || dorm[0].Nombre != "Jabón" || dorm[0].Valor != 20000 {
		t.Errorf("dormidos: %+v", dorm)
	}
}

func TestCorteDeCaja(t *testing.T) {
	s := abrirPrueba(t)
	uid := nuevoUsuario(t, s)
	coca := models.Producto{CodigoBarras: "1", Nombre: "Coca", PrecioCentavos: 2200, Stock: 50}
	s.CrearProducto(&coca)

	venderEn(t, s, uid, "2026-12-15 10:00:00", coca, 2)
	venderEn(t, s, uid, "2026-12-15 12:00:00", coca, 1)

	m, err := s.MovimientosDia(uid, "2026-12-15")
	if err != nil || m.Tickets != 2 || m.Efectivo != 6600 {
		t.Fatalf("movimientos: %+v %v", m, err)
	}

	c := Corte{UsuarioID: uid, Fecha: "2026-12-15", Fondo: 50000, Contado: 56000, HechoPor: uid, Diferencia: 999999}
	if err := s.GuardarCorte(&c); err != nil {
		t.Fatal(err)
	}
	if c.Diferencia != -600 {
		t.Errorf("la diferencia la calcula Go: se esperaba -600, quedó %d", c.Diferencia)
	}

	otro := Corte{UsuarioID: uid, Fecha: "2026-12-15", HechoPor: uid}
	if err := s.GuardarCorte(&otro); !errors.Is(err, ErrCorteExiste) {
		t.Errorf("corte repetido: %v", err)
	}

	cs, _ := s.Cortes(10)
	if len(cs) != 1 || cs[0].Cajero != "Cajero Prueba" || cs[0].Diferencia != -600 {
		t.Errorf("historial: %+v", cs)
	}
}
