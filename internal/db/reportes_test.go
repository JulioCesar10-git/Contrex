package db

import (
	"errors"
	"testing"
	"time"

	"contrex/internal/models"
)

// venderEn guarda una venta en una fecha dada (para probar los reportes).
func venderEn(t *testing.T, s *Store, uid int64, fecha string, p models.Producto, cant int64) {
	t.Helper()
	f, err := time.ParseInLocation(fmtFecha, fecha, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	v := models.Venta{
		UsuarioID:      uid,
		TotalCentavos:  p.PrecioCentavos * cant,
		PagadoCentavos: p.PrecioCentavos * cant,
		MetodoPago:     models.PagoEfectivo,
		Fecha:          f,
		Detalles:       []models.DetalleVenta{renglon(p, cant)},
	}
	if err := s.GuardarVenta(&v); err != nil {
		t.Fatal(err)
	}
}

func TestReportes(t *testing.T) {
	s := abrirPrueba(t)
	uid := nuevoUsuario(t, s)

	coca := models.Producto{CodigoBarras: "1", Nombre: "Coca", PrecioCentavos: 2200, CostoCentavos: 1500, Stock: 100}
	pan := models.Producto{CodigoBarras: "2", Nombre: "Pan", PrecioCentavos: 5000, CostoCentavos: 4000, Stock: 100}
	s.CrearProducto(&coca)
	s.CrearProducto(&pan)

	venderEn(t, s, uid, "2026-03-10 09:00:00", coca, 2) // marzo
	venderEn(t, s, uid, "2026-12-13 10:00:00", coca, 3) // hoy
	venderEn(t, s, uid, "2026-12-13 18:30:00", pan, 1)  // hoy

	r, err := s.ResumenDia("2026-12-13")
	if err != nil {
		t.Fatal(err)
	}
	if r.Ventas != 11600 || r.Ganancia != 3100 || r.Tickets != 2 || r.Piezas != 4 {
		t.Errorf("resumen incorrecto: %+v", r)
	}

	// Ganancia por mes.
	m, err := s.GananciaPorMes("2026")
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 12 || m[2] != 1400 || m[11] != 3100 || m[0] != 0 {
		t.Errorf("meses incorrectos: %v", m)
	}

	// Más vendidos desde el 1 de diciembre
	top, err := s.MasVendidos("2026-12-01", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 || top[0].Nombre != "Coca" || top[0].Piezas != 3 {
		t.Errorf("top incorrecto: %+v", top)
	}

	// Un día sin ventas da ceros, no error
	if r, err := s.ResumenDia("2020-01-01"); err != nil || r.Tickets != 0 {
		t.Errorf("día vacío: %+v %v", r, err)
	}
}

func TestTareas(t *testing.T) {
	s := abrirPrueba(t)

	a := Tarea{Texto: "Pedir refrescos", Fecha: "2026-12-20"}
	b := Tarea{Texto: "Pagar la luz", Fecha: "2026-12-15"}
	if err := s.CrearTarea(&a); err != nil {
		t.Fatal(err)
	}
	if err := s.CrearTarea(&b); err != nil {
		t.Fatal(err)
	}

	// Ordenadas por fecha
	ts, _ := s.Tareas()
	if len(ts) != 2 || ts[0].Texto != "Pagar la luz" {
		t.Fatalf("orden incorrecto: %+v", ts)
	}

	// Al marcarla como hecha, se va al final
	if err := s.MarcarTarea(b.ID, true); err != nil {
		t.Fatal(err)
	}
	ts, _ = s.Tareas()
	if ts[0].Texto != "Pedir refrescos" || !ts[1].Hecha {
		t.Errorf("las hechas deben ir al final: %+v", ts)
	}

	if err := s.BorrarTarea(a.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.BorrarTarea(a.ID); !errors.Is(err, ErrNoTarea) {
		t.Errorf("borrar dos veces: %v", err)
	}

	if err := s.CrearTarea(&Tarea{Texto: "  ", Fecha: "2026-12-15"}); !errors.Is(err, ErrTarea) {
		t.Errorf("texto vacío: %v", err)
	}
	if err := s.CrearTarea(&Tarea{Texto: "X", Fecha: "15/12/2026"}); !errors.Is(err, ErrFecha) {
		t.Errorf("fecha mal escrita: %v", err)
	}
}
