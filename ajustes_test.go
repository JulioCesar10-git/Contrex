package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAjustesServicio(t *testing.T) {
	k := nuevaCajaPrueba(t)
	a := &Ajustes{store: k.store, ses: k.ses}

	c, err := a.Ver()
	if err != nil || c.Mensaje == "" || c.Ancho != 32 {
		t.Fatalf("ajustes iniciales: %+v %v", c, err)
	}

	if _, err := a.Guardar(AConf{Nombre: "  "}); err == nil {
		t.Error("debe pedir el nombre del negocio")
	}
	if _, err := a.Guardar(AConf{Nombre: "Tienda", RFC: "123"}); err == nil {
		t.Error("debe rechazar un RFC inválido")
	}
	if _, err := a.Guardar(AConf{Nombre: "Tienda", Auto: true}); err == nil {
		t.Error("no debe activar 'imprimir al cobrar' sin impresora")
	}

	c, err = a.Guardar(AConf{Nombre: " Abarrotes Contreras ", RFC: "coja900101ab1", Ancho: 48, Mensaje: "Vuelva pronto"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Nombre != "Abarrotes Contreras" || c.RFC != "COJA900101AB1" {
		t.Errorf("no limpió los datos: %+v", c)
	}
	c, _ = a.Ver()
	if c.Ancho != 48 || c.Mensaje != "Vuelva pronto" {
		t.Errorf("no se guardó: %+v", c)
	}

	txt, err := a.Vista(AConf{Nombre: "Otra Tienda", Ancho: 32})
	if err != nil || !strings.Contains(txt, "OTRA TIENDA") {
		t.Errorf("vista: %v\n%s", err, txt)
	}
	if err := a.Prueba(AConf{Nombre: "X"}); err != ErrSinImpresora {
		t.Errorf("prueba sin impresora: %v", err)
	}
	if _, err := a.Impresoras(); err != nil {
		t.Errorf("impresoras: %v", err)
	}
}

func TestRespaldos(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	k := nuevaCajaPrueba(t)
	a := &Ajustes{store: k.store, ses: k.ses}

	r, err := a.Respaldar()
	if err != nil {
		t.Fatal(err)
	}
	if r.Tam == 0 || !strings.HasPrefix(r.Nombre, "contrex_") {
		t.Errorf("respaldo: %+v", r)
	}
	dir, _ := dirRespaldos()
	if _, err := os.Stat(filepath.Join(dir, r.Nombre)); err != nil {
		t.Errorf("no existe el archivo: %v", err)
	}

	l, err := a.Respaldos()
	if err != nil || len(l) != 1 || l[0].Nombre != r.Nombre {
		t.Errorf("lista: %+v %v", l, err)
	}
}
