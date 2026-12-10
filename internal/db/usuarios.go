package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"contrex/internal/models"
)

var ErrNoUsuario = errors.New("Usuario no encontrado")

func (s *Store) CrearUsuario(u *models.Usuario) error {
	if strings.TrimSpace(u.Nombre) == "" || strings.TrimSpace(u.Usuario) == "" {
		return errors.New("El nombre y el usuario son obligatorios")
	}
	if u.Rol != models.RolAdmin && u.Rol != models.RolCajero {
		return fmt.Errorf("Rol no valido: %q", u.Rol)
	}

	res, err := s.conn.Exec(`
		INSERT INTO usuarios (nombre, usuario, password_hash, rol)
		VALUES (?, ?, ?, ?)`,
		u.Nombre, u.Usuario, u.PasswordHash, string(u.Rol))
	if err != nil {
		return fmt.Errorf("No se pudo guardar el usuario %q: %w", u.Usuario, err)
	}
	if u.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	u.Activo = true
	return nil
}

// Busa un usuario por su nombre de inicio de sesion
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
