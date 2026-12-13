package db

import (
	"errors"
	"testing"

	"contrex/internal/models"
)

func TestCrearYBuscarUsuario(t *testing.T) {
	s := abrirPrueba(t)

	u := models.Usuario{Nombre: "Ana López", Usuario: "ana", PasswordHash: "x", Rol: models.RolCajero}
	if err := s.CrearUsuario(&u); err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 {
		t.Error("el usuario debería tener ID")
	}

	leido, err := s.UsuarioPor("ana")
	if err != nil {
		t.Fatal(err)
	}
	if leido.Nombre != "Ana López" || leido.Rol != models.RolCajero || !leido.Activo {
		t.Errorf("usuario leído incorrecto: %+v", leido)
	}
}

func TestUsuarioNoExiste(t *testing.T) {
	s := abrirPrueba(t)
	if _, err := s.UsuarioPor("nadie"); !errors.Is(err, ErrNoUsuario) {
		t.Errorf("se esperaba ErrNoUsuario, se obtuvo %v", err)
	}
}

func TestRolInvalido(t *testing.T) {
	s := abrirPrueba(t)
	u := models.Usuario{Nombre: "X", Usuario: "x", Rol: "jefe"}
	if err := s.CrearUsuario(&u); err == nil {
		t.Error("un rol que no es admin ni cajero debería dar error")
	}
}

func TestUsuarioDuplicado(t *testing.T) {
	s := abrirPrueba(t)
	a := models.Usuario{Nombre: "A", Usuario: "repetido", Rol: models.RolCajero}
	b := models.Usuario{Nombre: "B", Usuario: "repetido", Rol: models.RolAdmin}
	if err := s.CrearUsuario(&a); err != nil {
		t.Fatal(err)
	}
	if err := s.CrearUsuario(&b); err == nil {
		t.Error("no se deberían permitir dos usuarios con el mismo nombre de usuario")
	}
}

func TestContarAdminsYListar(t *testing.T) {
	s := abrirPrueba(t)

	if n, err := s.ContarAdmins(); err != nil || n != 0 {
		t.Fatalf("base nueva: n=%d err=%v", n, err)
	}
	s.CrearUsuario(&models.Usuario{Nombre: "Zoe", Usuario: "zoe", Rol: models.RolCajero})
	s.CrearUsuario(&models.Usuario{Nombre: "Ana", Usuario: "ana", Rol: models.RolAdmin})

	if n, _ := s.ContarAdmins(); n != 1 {
		t.Errorf("se esperaba 1 admin, hay %d", n)
	}
	us, err := s.Usuarios()
	if err != nil {
		t.Fatal(err)
	}
	if len(us) != 2 || us[0].Nombre != "Ana" {
		t.Errorf("lista incorrecta (debe ir ordenada por nombre): %+v", us)
	}
}
