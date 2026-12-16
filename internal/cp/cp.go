package cp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"
)

// Direccion de la API
var Base = "https://api.zippopotam.us/MX/"

// Espera maximo 6 segundos
var cliente = &http.Client{Timeout: 6 * time.Second}

var (
	ErrCP       = errors.New("El código postal debe tener 5 dígitos")
	ErrNoExiste = errors.New("No se encontró el código postal")
	ErrSinRed   = errors.New("No se pudo consultar el Código postal")
)

// Regresa el estado y colonias del Cp
type Info struct {
	CP       string
	Estado   string
	Colonias []string
}

// ES la forma de JSON de la API
type respuesta struct {
	CP     string `json:"post code"`
	Places []struct {
		Nombre string `json:"place name"`
		Estado string `json:"state"`
	} `json:"places"`
}

// Buscar consulta un codigo postal de 5 dígitos
func Buscar(codigo string) (Info, error) {
	if len(codigo) != 5 {
		return Info{}, ErrCP
	}
	for _, r := range codigo {
		if r < '0' || r > '9' {
			return Info{}, ErrCP
		}
	}

	res, err := cliente.Get(Base + codigo)
	if err != nil {
		return Info{}, ErrSinRed
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return Info{}, ErrNoExiste
	}
	if res.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("%w (respuesta %d)", ErrSinRed, res.StatusCode)
	}

	var r respuesta
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return Info{}, fmt.Errorf("respuesta inesperada de la API: %w", err)
	}
	if len(r.Places) == 0 {
		return Info{}, ErrNoExiste
	}

	// Colonias sin repetir y en orden alfabetico
	vistas := map[string]bool{}
	info := Info{CP: codigo, Estado: r.Places[0].Estado}
	for _, p := range r.Places {
		if !vistas[p.Nombre] {
			vistas[p.Nombre] = true
			info.Colonias = append(info.Colonias, p.Nombre)
		}
	}
	sort.Strings(info.Colonias)
	return info, nil
}
