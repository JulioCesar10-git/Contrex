package cp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func servidorFalso(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/90100":
			w.Write([]byte(`{"post code":"90100","country":"Mexico","places":[
				{"place name":"Ocotlan","state":"Tlaxcala","state abbreviation":"TLA"},
				{"place name":"El Mirador","state":"Tlaxcala","state abbreviation":"TLA"},
				{"place name":"Ocotlan","state":"Tlaxcala","state abbreviation":"TLA"}]}`))
		default:
			http.NotFound(w, r) // la API real responde 404 si no existe
		}
	}))
	t.Cleanup(srv.Close)

	antes := Base
	Base = srv.URL + "/"
	t.Cleanup(func() { Base = antes })
}

func TestBuscar(t *testing.T) {
	servidorFalso(t)

	i, err := Buscar("90100")
	if err != nil {
		t.Fatal(err)
	}
	if i.Estado != "Tlaxcala" {
		t.Errorf("estado: %q", i.Estado)
	}
	// Sin repetidos y en orden alfabetico
	if len(i.Colonias) != 2 || i.Colonias[0] != "El Mirador" {
		t.Errorf("colonias: %v", i.Colonias)
	}
}

func TestNoExiste(t *testing.T) {
	servidorFalso(t)
	if _, err := Buscar("00000"); !errors.Is(err, ErrNoExiste) {
		t.Errorf("se esperaba ErrNoExiste, se obtuvo %v", err)
	}
}

func TestCPInvalido(t *testing.T) {
	for _, c := range []string{"", "123", "123456", "9010a"} {
		if _, err := Buscar(c); !errors.Is(err, ErrCP) {
			t.Errorf("Buscar(%q): se esperaba ErrCP, se obtuvo %v", c, err)
		}
	}
}

func TestSinRed(t *testing.T) {
	antes := Base
	Base = "http://127.0.0.1:1/" // nadie escucha ahí
	defer func() { Base = antes }()

	if _, err := Buscar("90100"); !errors.Is(err, ErrSinRed) {
		t.Errorf("sin red: se esperaba ErrSinRed, se obtuvo %v", err)
	}
}
