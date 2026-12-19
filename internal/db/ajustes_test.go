package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAjustes(t *testing.T) {
	s := abrirPrueba(t)

	m, err := s.Ajustes()
	if err != nil || len(m) != 0 {
		t.Fatalf("al inicio no debe haber ajustes: %v %v", m, err)
	}

	if err := s.GuardarAjustes(map[string]string{"nombre": "Abarrotes Juli", "ancho": "32"}); err != nil {
		t.Fatal(err)
	}

	if err := s.GuardarAjustes(map[string]string{"nombre": "Abarrotes Contreras"}); err != nil {
		t.Fatal(err)
	}

	m, _ = s.Ajustes()
	if m["nombre"] != "Abarrotes Contreras" || m["ancho"] != "32" || len(m) != 2 {
		t.Errorf("ajustes: %v", m)
	}
}

func TestRespaldar(t *testing.T) {
	s := abrirPrueba(t)
	s.GuardarAjustes(map[string]string{"nombre": "Tienda"})

	ruta := filepath.Join(t.TempDir(), "respaldo.db")
	if err := s.Respaldar(ruta); err != nil {
		t.Fatal(err)
	}

	r, err := Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	m, _ := r.Ajustes()
	if m["nombre"] != "Tienda" {
		t.Errorf("el respaldo no trae los datos: %v", m)
	}
	if info, _ := os.Stat(ruta); info == nil || info.Size() == 0 {
		t.Error("el respaldo está vacío")
	}
}
