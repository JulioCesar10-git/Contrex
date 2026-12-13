package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"contrex/internal/models"
)

var ErrNoUsuario = errors.New("usuario no encontrado")

// CrearUsuario guarda un usuario nuevo y le asigna su ID
func (s *Store) CrearUsuario(u *models.Usuario) error {
	if strings.TrimSpace(u.Nombre) == "" || strings.TrimSpace(u.Usuario) == "" {
		return errors.New("el nombre y el usuario son obligatorios")
	}
	if u.Rol != models.RolAdmin && u.Rol != models.RolCajero {
		return fmt.Errorf("rol no válido: %q", u.Rol)
	}

	res, err := s.conn.Exec(`
		INSERT INTO usuarios (nombre, usuario, password_hash, rol)
		VALUES (?, ?, ?, ?)`,
		u.Nombre, u.Usuario, u.PasswordHash, string(u.Rol))
	if err != nil {
		return fmt.Errorf("no se pudo guardar el usuario %q: %w", u.Usuario, err)
	}
	if u.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	u.Activo = true
	return nil
}

// UsuarioPor busca un usuario por su nombre de inicio de sesion
func (s *Store) UsuarioPor(usuario string) (models.Usuario, error) {
	var u models.Usuario
	var rol string

	err := s.conn.QueryRow(`
		SELECT id, nombre, usuario, password_hash, rol, activo
		FROM usuarios WHERE usuario = ?`, usuario).
		Scan(&u.ID, &u.Nombre, &u.Usuario, &u.PasswordHash, &rol, &u.Activo)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNoUsuario
	}
	u.Rol = models.Rol(rol)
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
	filas, err := s.conn.Query(`
		SELECT id, nombre, usuario, password_hash, rol, activo
		FROM usuarios ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var us []models.Usuario
	for filas.Next() {
		var u models.Usuario
		var rol string
		if err := filas.Scan(&u.ID, &u.Nombre, &u.Usuario, &u.PasswordHash, &rol, &u.Activo); err != nil {
			return nil, err
		}
		u.Rol = models.Rol(rol)
		us = append(us, u)
	}
	return us, filas.Err()
}
