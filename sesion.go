package main

import (
	"errors"
	"strings"
	"sync"
	"time"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

var (
	ErrLogin     = errors.New("usuario o contraseña incorrectos")
	ErrSinSesion = errors.New("inicia sesión primero")
	ErrPermiso   = errors.New("solo el administrador puede hacer esto")
	ErrYaHayAdm  = errors.New("ya existe un administrador")
	ErrTuCuenta  = errors.New("no puedes desactivarte ni quitarte el rol de administrador a ti mismo")
	ErrTelefono  = errors.New("el teléfono debe tener 10 dígitos")
	ErrCorreo    = errors.New("el correo no parece válido")
)

// Sesion sabe quién está usando la app en este momento
type Sesion struct {
	mu    sync.Mutex
	store *db.Store
	u     *models.Usuario // nil = nadie ha iniciado sesión
}

type Usr struct {
	ID       int64  `json:"id"`
	Nombre   string `json:"nombre"`
	Usuario  string `json:"usuario"`
	Rol      string `json:"rol"`
	Activo   bool   `json:"activo"`
	Foto     string `json:"foto"`
	Telefono string `json:"telefono"`
	Correo   string `json:"correo"`
	Ventas   int64  `json:"ventas"` // ventas de este mes
}

// UsrForm es lo que manda React al guardar desde la ventana de usuario
type UsrForm struct {
	ID       int64  `json:"id"` // 0 = nuevo
	Nombre   string `json:"nombre"`
	Usuario  string `json:"usuario"`
	Rol      string `json:"rol"`
	Activo   bool   `json:"activo"`
	Foto     string `json:"foto"`
	Telefono string `json:"telefono"`
	Correo   string `json:"correo"`
	Clave    string `json:"clave"` // obligatoria al crear; vacía al editar = no cambiarla
}

func aUsr(u models.Usuario) Usr {
	return Usr{
		ID: u.ID, Nombre: u.Nombre, Usuario: u.Usuario, Rol: string(u.Rol), Activo: u.Activo,
		Foto: u.Foto, Telefono: u.Telefono, Correo: u.Correo,
	}
}

func NuevaSesion(store *db.Store) *Sesion {
	return &Sesion{store: store}
}

// Inicial dice si todavía no hay administrador
func (s *Sesion) Inicial() (bool, error) {
	n, err := s.store.ContarAdmins()
	return n == 0, err
}

// Configurar crea el primer administrador y entra con él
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

// Entrar revisa usuario y contraseña y, si son correctos, inicia la sesion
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

// Salir cierra la sesion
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

// Usuarios lista a todos los usuarios con sus ventas del mes (solo admin)
func (s *Sesion) Usuarios() ([]Usr, error) {
	if !s.admin() {
		return nil, ErrPermiso
	}
	us, err := s.store.Usuarios()
	if err != nil {
		return nil, err
	}

	hoy := time.Now()
	inicio := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	ventas, err := s.store.VentasPorUsuario(inicio)
	if err != nil {
		return nil, err
	}

	out := make([]Usr, 0, len(us))
	for _, u := range us {
		x := aUsr(u)
		x.Ventas = ventas[u.ID] // si no vendió nada, el mapa da 0
		out = append(out, x)
	}
	return out, nil
}

// Guardar crea un usuario (ID 0) o actualiza uno existente (solo admin)
func (s *Sesion) Guardar(f UsrForm) (Usr, error) {
	if !s.admin() {
		return Usr{}, ErrPermiso
	}

	tel, err := limpiarTel(f.Telefono)
	if err != nil {
		return Usr{}, err
	}
	correo := strings.TrimSpace(f.Correo)
	if correo != "" && !strings.Contains(correo, "@") {
		return Usr{}, ErrCorreo
	}

	u := models.Usuario{
		ID:       f.ID,
		Nombre:   strings.TrimSpace(f.Nombre),
		Usuario:  strings.TrimSpace(f.Usuario),
		Rol:      models.Rol(f.Rol),
		Activo:   f.Activo,
		Foto:     f.Foto,
		Telefono: tel,
		Correo:   correo,
	}

	// ---- Nuevo ----
	if u.ID == 0 {
		if u.PasswordHash, err = services.Cifrar(f.Clave); err != nil {
			return Usr{}, err
		}
		if err := s.store.CrearUsuario(&u); err != nil {
			return Usr{}, err
		}
		return aUsr(u), nil
	}

	// ---- Editar ----
	yo := s.id()
	if u.ID == yo && (!u.Activo || u.Rol != models.RolAdmin) {
		return Usr{}, ErrTuCuenta
	}
	if err := s.store.ActualizarUsuario(u); err != nil {
		return Usr{}, err
	}
	if f.Clave != "" {
		hash, err := services.Cifrar(f.Clave)
		if err != nil {
			return Usr{}, err
		}
		if err := s.store.CambiarClave(u.ID, hash); err != nil {
			return Usr{}, err
		}
	}

	// Si te editaste a ti mismo actualiza la sesión
	if u.ID == yo {
		if nuevo, err := s.store.UsuarioPorID(yo); err == nil {
			s.mu.Lock()
			s.u = &nuevo
			s.mu.Unlock()
		}
	}
	return aUsr(u), nil
}

// Crear da de alta un usuario nuevo (solo admin)
func (s *Sesion) Crear(nombre, usuario, clave, rol string) (Usr, error) {
	return s.Guardar(UsrForm{Nombre: nombre, Usuario: usuario, Clave: clave, Rol: rol, Activo: true})
}

// id regresa el ID del usuario dentro, o 0 si no hay sesion
func (s *Sesion) id() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.u == nil {
		return 0
	}
	return s.u.ID
}

// admin dice si quien está dentro es administrador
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

func limpiarTel(t string) (string, error) {
	var b strings.Builder
	for _, r := range t {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if d != "" && len(d) != 10 {
		return "", ErrTelefono
	}
	return d, nil
}
