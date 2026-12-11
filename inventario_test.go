package main

import (
	"errors"
	"path/filepath"
	"testing"

	"contrex/internal/db"
)

func nuevoInvPrueba(t *testing.T) *Inventario {
	t.Helper()
	store, err := db.Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Cerrar() })
	return &Inventario{store: store}
}

func TestInvCrearYEditar(t *testing.T) {
	v := nuevoInvPrueba(t)

	p, err := v.Guardar(Prod{Codigo: "111", Nombre: "Coca-Cola", Precio: 2200, Costo: 1500, Stock: 10, Minimo: 3})
	if err != nil {
		t.Fatal(err)
	}
	if p.ID == 0 {
		t.Fatal("el producto nuevo debería tener ID")
	}

	// Editar: sube el precio y baja el stock por debajo del mínimo.
	p.Precio = 2500
	p.Stock = 2
	p, err = v.Guardar(p)
	if err != nil {
		t.Fatal(err)
	}
	if p.Precio != 2500 || !p.Bajo {
		t.Errorf("después de editar: %+v", p)
	}

	todos, err := v.Buscar("")
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 {
		t.Errorf("editar no debe crear otro producto; hay %d", len(todos))
	}
}

func TestInvCodigoRepetido(t *testing.T) {
	v := nuevoInvPrueba(t)
	if _, err := v.Guardar(Prod{Codigo: "111", Nombre: "A", Precio: 100}); err != nil {
		t.Fatal(err)
	}
	b, err := v.Guardar(Prod{Codigo: "222", Nombre: "B", Precio: 100})
	if err != nil {
		t.Fatal(err)
	}

	// Crear otro con el mismo código.
	if _, err := v.Guardar(Prod{Codigo: "111", Nombre: "C", Precio: 100}); !errors.Is(err, ErrCodigo) {
		t.Errorf("crear con código repetido: se obtuvo %v", err)
	}
	// Editar B poniéndole el código de A.
	b.Codigo = "111"
	if _, err := v.Guardar(b); !errors.Is(err, ErrCodigo) {
		t.Errorf("editar con código repetido: se obtuvo %v", err)
	}
}

func TestInvBuscarYBajos(t *testing.T) {
	v := nuevoInvPrueba(t)
	v.Guardar(Prod{Codigo: "1", Nombre: "Sabritas Limón", Precio: 2000, Stock: 2, Minimo: 5})
	v.Guardar(Prod{Codigo: "2", Nombre: "Sabritas Original", Precio: 2000, Stock: 20, Minimo: 5})
	v.Guardar(Prod{Codigo: "3", Nombre: "Leche", Precio: 2890, Stock: 1, Minimo: 4})

	if r, _ := v.Buscar("sab"); len(r) != 2 {
		t.Errorf("buscar 'sab': se esperaban 2, hubo %d", len(r))
	}
	if r, _ := v.Bajos(); len(r) != 2 {
		t.Errorf("stock bajo: se esperaban 2, hubo %d", len(r))
	}
	if r, _ := v.Buscar("nada"); r == nil {
		t.Error("sin resultados debe regresar [] y no nil")
	}
}

func TestInvValidacion(t *testing.T) {
	v := nuevoInvPrueba(t)
	if _, err := v.Guardar(Prod{Codigo: "1", Nombre: "  ", Precio: 100}); err == nil {
		t.Error("un nombre vacío debería dar error")
	}
	if _, err := v.Guardar(Prod{Codigo: "1", Nombre: "X", Precio: -5}); err == nil {
		t.Error("un precio negativo debería dar error")
	}
}
