package db

import (
	"errors"
	"testing"

	"contrex/internal/models"
)

func TestHistorialYCancelar(t *testing.T) {
	s := abrirPrueba(t)
	uid := nuevoUsuario(t, s)

	coca := models.Producto{CodigoBarras: "1", Nombre: "Coca", Categoria: "Bebidas", PrecioCentavos: 2200, CostoCentavos: 1500, Stock: 20}
	pan := models.Producto{CodigoBarras: "2", Nombre: "Pan", PrecioCentavos: 5000, CostoCentavos: 4000, Stock: 20}
	s.CrearProducto(&coca)
	s.CrearProducto(&pan)

	venderEn(t, s, uid, "2026-11-30 20:00:00", coca, 1)
	venderEn(t, s, uid, "2026-12-02 10:00:00", coca, 3)
	venderEn(t, s, uid, "2026-12-05 12:00:00", pan, 2)

	ms, err := s.Meses()
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 || ms[0].Mes != "2026-12" || ms[0].Tickets != 2 || ms[0].Total != 16600 {
		t.Fatalf("meses incorrectos: %+v", ms)
	}

	ts, _ := s.Tickets("2026-12-01", "2026-12-31")
	if len(ts) != 2 || ts[0].Cajero != "Cajero Prueba" || ts[0].Piezas != 2 {
		t.Errorf("tickets incorrectos: %+v", ts)
	}
	ps, _ := s.Vendidos("2026-12-01", "2026-12-31")
	if len(ps) != 2 || ps[0].Nombre != "Coca" || ps[0].Categoria != "Bebidas" || ps[0].Ganancia != 2100 {
		t.Errorf("productos incorrectos: %+v", ps)
	}

	ls, _ := s.Lineas(ts[0].ID)
	if len(ls) != 1 || ls[0].Nombre != "Pan" || ls[0].Cant != 2 {
		t.Errorf("líneas incorrectas: %+v", ls)
	}

	if err := s.CancelarVenta(ts[0].ID); err != nil {
		t.Fatal(err)
	}
	p, _ := s.ProductoPorCodigo("2")
	if p.Stock != 20 {
		t.Errorf("el stock del pan debería regresar a 20, quedó en %d", p.Stock)
	}
	if err := s.CancelarVenta(ts[0].ID); !errors.Is(err, ErrYaCancelada) {
		t.Errorf("cancelar dos veces: %v", err)
	}

	ms, _ = s.Meses()
	if ms[0].Tickets != 1 || ms[0].Total != 6600 {
		t.Errorf("la cancelada no debe contar: %+v", ms[0])
	}
	ts, _ = s.Tickets("2026-12-01", "2026-12-31")
	if len(ts) != 2 || !ts[0].Cancelada {
		t.Errorf("la cancelada debe seguir en la lista, marcada: %+v", ts)
	}
	if r, _ := s.ResumenDia("2026-12-05"); r.Tickets != 0 {
		t.Errorf("el dashboard tampoco debe contarla: %+v", r)
	}
}
