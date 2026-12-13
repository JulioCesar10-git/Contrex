package services

import (
	"errors"
	"testing"
)

func TestCifrarYVerificar(t *testing.T) {
	h, err := Cifrar("secreto123")
	if err != nil {
		t.Fatal(err)
	}
	if h == "secreto123" {
		t.Fatal("El hash no debe de ser la contraseña tal cual")
	}
	if !Verificar(h, "secreto123") {
		t.Error("La contraseña correcta deberia pasar")
	}
	if Verificar(h, "otra") {
		t.Error("Una contraseña incorrecta no deberia pasar")
	}
}

func TestMismaClaveDistintoHash(t *testing.T) {
	a, _ := Cifrar("secreto123")
	b, _ := Cifrar("secreto123")
	if a == b {
		t.Error("dos hashes de la misma contraseña deberían ser distintos")
	}
}

func TestClaveCorta(t *testing.T) {
	if _, err := Cifrar("123"); !errors.Is(err, ErrClave) {
		t.Errorf("se esperaba ErrClave, se obtuvo %v", err)
	}
}
