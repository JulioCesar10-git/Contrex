package main

import (
	"errors"
	"path/filepath"
	"testing"

	"contrex/internal/db"
	"contrex/internal/services"
)

// nuevaSesPrueba abre una base temporal y regresa la sesión, sin nadie dentro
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

	// Entra el cajero: ya no puede administrar usuarios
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

func TestEditarUsuario(t *testing.T) {
	_, s := sesAdmin(t)

	ana, err := s.Guardar(UsrForm{Nombre: "Ana", Usuario: "ana", Rol: "cajero", Activo: true,
		Clave: "cajera123", Telefono: "345 782-2182", Correo: "ana@tienda.com"})
	if err != nil {
		t.Fatal(err)
	}
	if ana.Telefono != "3457822182" {
		t.Errorf("el teléfono debe quedar solo con dígitos: %q", ana.Telefono)
	}

	// Editar sin contraseña: la anterior sigue sirviendo
	f := UsrForm{ID: ana.ID, Nombre: "Ana López", Usuario: "ana", Rol: "cajero", Activo: true}
	if _, err := s.Guardar(f); err != nil {
		t.Fatal(err)
	}
	// Desactivarla: ya no puede entrar
	f.Activo = false
	if _, err := s.Guardar(f); err != nil {
		t.Fatal(err)
	}
	s.Salir()
	if _, err := s.Entrar("ana", "cajera123"); !errors.Is(err, ErrLogin) {
		t.Errorf("un usuario desactivado no debe poder entrar: %v", err)
	}
}

func TestNoTeQuedasFuera(t *testing.T) {
	_, s := sesAdmin(t)
	yo := s.Actual()

	f := UsrForm{ID: yo.ID, Nombre: yo.Nombre, Usuario: yo.Usuario, Rol: "cajero", Activo: true}
	if _, err := s.Guardar(f); !errors.Is(err, ErrTuCuenta) {
		t.Errorf("no te debes poder quitar el rol de admin: %v", err)
	}
	f.Rol, f.Activo = "admin", false
	if _, err := s.Guardar(f); !errors.Is(err, ErrTuCuenta) {
		t.Errorf("no te debes poder desactivar: %v", err)
	}

	f.Activo, f.Nombre = true, "Julio C."
	if _, err := s.Guardar(f); err != nil {
		t.Fatal(err)
	}
	if s.Actual().Nombre != "Julio C." {
		t.Error("la sesión debería tener el nombre nuevo")
	}
}

func TestDatosInvalidos(t *testing.T) {
	_, s := sesAdmin(t)
	base := UsrForm{Nombre: "B", Usuario: "b", Rol: "cajero", Activo: true, Clave: "123456"}

	x := base
	x.Telefono = "12345"
	if _, err := s.Guardar(x); !errors.Is(err, ErrTelefono) {
		t.Errorf("teléfono corto: %v", err)
	}
	x = base
	x.Correo = "sin-arroba"
	if _, err := s.Guardar(x); !errors.Is(err, ErrCorreo) {
		t.Errorf("correo sin @: %v", err)
	}
	x = base
	x.Usuario = "admin" // ya lo usa el administrador
	if _, err := s.Guardar(x); !errors.Is(err, db.ErrUsuarioExiste) {
		t.Errorf("usuario repetido: %v", err)
	}
}

func TestVentasDelMes(t *testing.T) {
	k := nuevaCajaPrueba(t)
	k.Escanear("111")
	if _, err := k.Cobrar(5000, "efectivo"); err != nil {
		t.Fatal(err)
	}
	us, err := k.ses.Usuarios()
	if err != nil {
		t.Fatal(err)
	}
	if len(us) != 1 || us[0].Ventas != 1 {
		t.Errorf("el admin debería tener 1 venta este mes: %+v", us)
	}
}
