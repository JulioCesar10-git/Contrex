package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"contrex/internal/models"
)

var (
	ErrNoUsuario     = errors.New("usuario no encontrado")
	ErrUsuarioExiste = errors.New("ya existe otro usuario con ese nombre de inicio de sesión")
)

// Columnas que leemos siempre, en el mismo orden que escanearUsuario
const columnasUsuario = `id, nombre, usuario, password_hash, rol, activo, foto, telefono, correo`

func escanearUsuario(e escaner) (models.Usuario, error) {
	var u models.Usuario
	var rol string
	err := e.Scan(&u.ID, &u.Nombre, &u.Usuario, &u.PasswordHash, &rol, &u.Activo,
		&u.Foto, &u.Telefono, &u.Correo)
	u.Rol = models.Rol(rol)
	return u, err
}

// validarUsuario revisa los datos que comparten crear y actualizar
func validarUsuario(u models.Usuario) error {
	if strings.TrimSpace(u.Nombre) == "" || strings.TrimSpace(u.Usuario) == "" {
		return errors.New("el nombre y el usuario son obligatorios")
	}
	if u.Rol != models.RolAdmin && u.Rol != models.RolCajero {
		return fmt.Errorf("rol no válido: %q", u.Rol)
	}
	if len(u.Foto) > 500_000 {
		return errors.New("la foto es demasiado grande")
	}
	return nil
}

// usuarioRepetido dice si OTRO usuario ya usa ese nombre de inicio de sesión
func (s *Store) usuarioRepetido(usuario string, id int64) (bool, error) {
	var n int
	err := s.conn.QueryRow(
		`SELECT COUNT(*) FROM usuarios WHERE usuario = ? AND id <> ?`, usuario, id).Scan(&n)
	return n > 0, err
}

// CrearUsuario guarda un usuario nuevo y le asigna su ID
func (s *Store) CrearUsuario(u *models.Usuario) error {
	if err := validarUsuario(*u); err != nil {
		return err
	}
	if rep, err := s.usuarioRepetido(u.Usuario, 0); err != nil {
		return err
	} else if rep {
		return ErrUsuarioExiste
	}

	res, err := s.conn.Exec(`
		INSERT INTO usuarios (nombre, usuario, password_hash, rol, foto, telefono, correo)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.Nombre, u.Usuario, u.PasswordHash, string(u.Rol), u.Foto, u.Telefono, u.Correo)
	if err != nil {
		return fmt.Errorf("no se pudo guardar el usuario %q: %w", u.Usuario, err)
	}
	if u.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	u.Activo = true
	return nil
}

// ActualizarUsuario guarda los cambios de un usuario -- No toca la contraseña --
func (s *Store) ActualizarUsuario(u models.Usuario) error {
	if err := validarUsuario(u); err != nil {
		return err
	}
	if rep, err := s.usuarioRepetido(u.Usuario, u.ID); err != nil {
		return err
	} else if rep {
		return ErrUsuarioExiste
	}

	res, err := s.conn.Exec(`
		UPDATE usuarios
		SET nombre = ?, usuario = ?, rol = ?, activo = ?, foto = ?, telefono = ?, correo = ?
		WHERE id = ?`,
		u.Nombre, u.Usuario, string(u.Rol), u.Activo, u.Foto, u.Telefono, u.Correo, u.ID)
	if err != nil {
		return fmt.Errorf("no se pudo actualizar el usuario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoUsuario
	}
	return nil
}

// CambiarClave guarda un hash de contraseña nuevo
func (s *Store) CambiarClave(id int64, hash string) error {
	res, err := s.conn.Exec(`UPDATE usuarios SET password_hash = ? WHERE id = ?`, hash, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoUsuario
	}
	return nil
}

// UsuarioPor busca un usuario por su nombre de inicio de sesion
func (s *Store) UsuarioPor(usuario string) (models.Usuario, error) {
	u, err := escanearUsuario(s.conn.QueryRow(
		`SELECT `+columnasUsuario+` FROM usuarios WHERE usuario = ?`, usuario))
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNoUsuario
	}
	return u, err
}

// UsuarioPorID busca un usuario por su ID
func (s *Store) UsuarioPorID(id int64) (models.Usuario, error) {
	u, err := escanearUsuario(s.conn.QueryRow(
		`SELECT `+columnasUsuario+` FROM usuarios WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNoUsuario
	}
	return u, err
}

// ContarAdmins dice cuántos administradores activos hay
func (s *Store) ContarAdmins() (int, error) {
	var n int
	err := s.conn.QueryRow(
		`SELECT COUNT(*) FROM usuarios WHERE rol = 'admin' AND activo = 1`).Scan(&n)
	return n, err
}

// Usuarios regresa todos los usuarios, ordenados por nombre
func (s *Store) Usuarios() ([]models.Usuario, error) {
	filas, err := s.conn.Query(`SELECT ` + columnasUsuario + ` FROM usuarios ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var us []models.Usuario
	for filas.Next() {
		u, err := escanearUsuario(filas)
		if err != nil {
			return nil, err
		}
		us = append(us, u)
	}
	return us, filas.Err()
}

// VentasPorUsuario cuenta cuántas ventas hizo cada usuario desde una fecha
func (s *Store) VentasPorUsuario(desde string) (map[int64]int64, error) {
	filas, err := s.conn.Query(`
		SELECT usuario_id, COUNT(*) FROM ventas
		WHERE substr(fecha, 1, 10) >= ?
		GROUP BY usuario_id`, desde)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	m := map[int64]int64{}
	for filas.Next() {
		var id, n int64
		if err := filas.Scan(&id, &n); err != nil {
			return nil, err
		}
		m[id] = n
	}
	return m, filas.Err()
}
