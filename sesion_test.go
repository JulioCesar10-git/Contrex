package main

import (
	"errors"
	"path/filepath"
	"testing"

	"contrex/internal/db"
	"contrex/internal/services"
)

// nuevaSesPrueba abre una base temporal y regresa la sesión sin nadie dentro
func nuevaSesPrueba(t *testing.T) (*db.Store, *Sesion) {
	t.Helper()
	store, err := db.Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Cerrar() })
	return store, NuevaSesion(store)
}

// sesAdmin regresa una sesión con el admin ya dentro
func sesAdmin(t *testing.T) (*db.Store, *Sesion) {
	t.Helper()
	store, s := nuevaSesPrueba(t)
	if _, err := s.Configurar("Admin", "admin", "admin123"); err != nil {
		t.Fatal(err)
	}
	return store, s
}

func TestPrimerAdmin(t *testing.T) {
	_, s := nuevaSesPrueba(t)

	if ini, _ := s.Inicial(); !ini {
		t.Fatal("una base nueva debería pedir crear el admin")
	}
	u, err := s.Configurar("Julio", "julio", "secreto123")
	if err != nil {
		t.Fatal(err)
	}
	if u.Rol != "admin" || s.Actual() == nil {
		t.Errorf("debería quedar dentro como admin: %+v", u)
	}
	if ini, _ := s.Inicial(); ini {
		t.Error("ya no debería pedir crear el admin")
	}
	if _, err := s.Configurar("Otro", "otro", "secreto123"); !errors.Is(err, ErrYaHayAdm) {
		t.Errorf("no se debe poder crear otro admin así: %v", err)
	}
}

func TestEntrarYSalir(t *testing.T) {
	_, s := sesAdmin(t)
	s.Salir()
	if s.Actual() != nil {
		t.Fatal("después de Salir no debe haber nadie")
	}

	if _, err := s.Entrar("admin", "mala"); !errors.Is(err, ErrLogin) {
		t.Errorf("contraseña mala: %v", err)
	}
	if _, err := s.Entrar("nadie", "admin123"); !errors.Is(err, ErrLogin) {
		t.Errorf("usuario inexistente debe dar el MISMO error: %v", err)
	}
	if _, err := s.Entrar("admin", "admin123"); err != nil {
		t.Errorf("credenciales correctas: %v", err)
	}
}

func TestPermisos(t *testing.T) {
	_, s := sesAdmin(t)

	// El admin crea un cajero
	if _, err := s.Crear("Ana", "ana", "cajera123", "cajero"); err != nil {
		t.Fatal(err)
	}
	if us, _ := s.Usuarios(); len(us) != 2 {
		t.Errorf("debería haber 2 usuarios, hay %d", len(us))
	}

	// Entra el cajero
	s.Salir()
	if _, err := s.Entrar("ana", "cajera123"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Usuarios(); !errors.Is(err, ErrPermiso) {
		t.Errorf("un cajero no debe ver usuarios: %v", err)
	}
	if _, err := s.Crear("X", "x", "123456", "admin"); !errors.Is(err, ErrPermiso) {
		t.Errorf("un cajero no debe crear usuarios: %v", err)
	}
}

func TestClaveCortaAlCrear(t *testing.T) {
	_, s := sesAdmin(t)
	if _, err := s.Crear("B", "b", "123", "cajero"); !errors.Is(err, services.ErrClave) {
		t.Errorf("se esperaba ErrClave, se obtuvo %v", err)
	}
}
