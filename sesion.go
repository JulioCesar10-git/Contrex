package main

import (
	"errors"
	"strings"
	"sync"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

var (
	ErrLogin     = errors.New("usuario o contraseña incorrectos")
	ErrSinSesion = errors.New("inicia sesión primero")
	ErrPermiso   = errors.New("solo el administrador puede hacer esto")
	ErrYaHayAdm  = errors.New("ya existe un administrador")
)

// Sesion sabe quién está usando la app en este momento
type Sesion struct {
	mu    sync.Mutex
	store *db.Store
	u     *models.Usuario // nil = nadie ha iniciado sesión
}

type Usr struct {
	ID      int64  `json:"id"`
	Nombre  string `json:"nombre"`
	Usuario string `json:"usuario"`
	Rol     string `json:"rol"`
	Activo  bool   `json:"activo"`
}

func aUsr(u models.Usuario) Usr {
	return Usr{ID: u.ID, Nombre: u.Nombre, Usuario: u.Usuario, Rol: string(u.Rol), Activo: u.Activo}
}

func NuevaSesion(store *db.Store) *Sesion {
	return &Sesion{store: store}
}

// ---------- Para React ----------

// Inicial dice si todavía no hay administrador 
func (s *Sesion) Inicial() (bool, error) {
	n, err := s.store.ContarAdmins()
	return n == 0, err
}

// Crea el primer administrador
// Solo funciona si todavía no hay ninguno
func (s *Sesion) Configurar(nombre, usuario, clave string) (Usr, error) {
	ini, err := s.Inicial()
	if err != nil {
		return Usr{}, err
	}
	if !ini {
		return Usr{}, ErrYaHayAdm
	}
	u, err := s.crear(nombre, usuario, clave, models.RolAdmin)
	if err != nil {
		return Usr{}, err
	}
	s.mu.Lock()
	s.u = &u
	s.mu.Unlock()
	return aUsr(u), nil
}

// Entrar revisa usuario y contraseña y si son correctos, inicia la sesion
func (s *Sesion) Entrar(usuario, clave string) (Usr, error) {
	u, err := s.store.UsuarioPor(strings.TrimSpace(usuario))
	if errors.Is(err, db.ErrNoUsuario) {
		return Usr{}, ErrLogin
	}
	if err != nil {
		return Usr{}, err
	}
	if !u.Activo || !services.Verificar(u.PasswordHash, clave) {
		return Usr{}, ErrLogin
	}

	s.mu.Lock()
	s.u = &u
	s.mu.Unlock()
	return aUsr(u), nil
}

// Salir cierra la sesión
func (s *Sesion) Salir() {
	s.mu.Lock()
	s.u = nil
	s.mu.Unlock()
}

// Actual regresa quién está dentro, o null si nadie
func (s *Sesion) Actual() *Usr {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.u == nil {
		return nil
	}
	u := aUsr(*s.u)
	return &u
}

// Usuarios lista a todos los usuarios (solo admin)
func (s *Sesion) Usuarios() ([]Usr, error) {
	if !s.admin() {
		return nil, ErrPermiso
	}
	us, err := s.store.Usuarios()
	out := make([]Usr, 0, len(us))
	for _, u := range us {
		out = append(out, aUsr(u))
	}
	return out, err
}

// Crear da de alta un usuario nuevo (solo admin) rol: "admin" o "cajero"
func (s *Sesion) Crear(nombre, usuario, clave, rol string) (Usr, error) {
	if !s.admin() {
		return Usr{}, ErrPermiso
	}
	u, err := s.crear(nombre, usuario, clave, models.Rol(rol))
	return aUsr(u), err
}


// id regresa el ID del usuario dentro o 0 si no hay sesión.
func (s *Sesion) id() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.u == nil {
		return 0
	}
	return s.u.ID
}

// admin dice si quien está dentro es administrador.
func (s *Sesion) admin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.u != nil && s.u.Rol == models.RolAdmin
}

func (s *Sesion) crear(nombre, usuario, clave string, rol models.Rol) (models.Usuario, error) {
	hash, err := services.Cifrar(clave)
	if err != nil {
		return models.Usuario{}, err
	}
	u := models.Usuario{
		Nombre:       strings.TrimSpace(nombre),
		Usuario:      strings.TrimSpace(usuario),
		PasswordHash: hash,
		Rol:          rol,
	}
	err = s.store.CrearUsuario(&u)
	return u, err
}
