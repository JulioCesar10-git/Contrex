package services

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var ErrClave = errors.New("La contraseña debe tener al menos 6 caracteres")

func Cifrar(clave string) (string, error) {
	if len(clave) < 6 {
		return "", ErrClave
	}
	h, err := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.DefaultCost)
	return string(h), err
}

func Verificar(hash, clave string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(clave)) == nil
}
