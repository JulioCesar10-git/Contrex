package main

import (
	"strings"

	"contrex/internal/cp"
	"contrex/internal/db"
)

// Proveedores es el servicio de la sección Proveedores
type Proveedores struct {
	store *db.Store
	ses   *Sesion
}

type Prov struct {
	ID        int64  `json:"id"`
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Telefono  string `json:"telefono"`
	Correo    string `json:"correo"`
	CP        string `json:"cp"`
	Estado    string `json:"estado"`
	Colonia   string `json:"colonia"`
	Calle     string `json:"calle"`
	Numero    string `json:"numero"`
	Productos int64  `json:"productos"` // solo lectura
	Bajos     int64  `json:"bajos"`     // solo lectura: productos por resurtir
}

// CPInfo es lo que regresa la búsqueda de código postal
type CPInfo struct {
	CP       string   `json:"cp"`
	Estado   string   `json:"estado"`
	Colonias []string `json:"colonias"`
}

// Lista regresa todos los proveedores
func (v *Proveedores) Lista() ([]Prov, error) {
	if !v.ses.admin() {
		return nil, ErrPermiso
	}
	ps, err := v.store.Proveedores()
	out := make([]Prov, 0, len(ps))
	for _, p := range ps {
		out = append(out, Prov{
			ID: p.ID, Nombre: p.Nombre, Tipo: p.Tipo, Telefono: p.Telefono, Correo: p.Correo,
			CP: p.CP, Estado: p.Estado, Colonia: p.Colonia, Calle: p.Calle, Numero: p.Numero,
			Productos: p.Productos, Bajos: p.Bajos,
		})
	}
	return out, err
}

// Guardar crea (ID 0) o actualiza un proveedor
func (v *Proveedores) Guardar(p Prov) (Prov, error) {
	if !v.ses.admin() {
		return Prov{}, ErrPermiso
	}
	tel, err := limpiarTel(p.Telefono) // la misma función que usan los usuarios
	if err != nil {
		return Prov{}, err
	}
	correo := strings.TrimSpace(p.Correo)
	if correo != "" && !strings.Contains(correo, "@") {
		return Prov{}, ErrCorreo
	}
	if c := strings.TrimSpace(p.CP); c != "" && len(c) != 5 {
		return Prov{}, cp.ErrCP
	}

	d := db.Proveedor{
		ID: p.ID, Nombre: strings.TrimSpace(p.Nombre), Tipo: p.Tipo, Telefono: tel, Correo: correo,
		CP: strings.TrimSpace(p.CP), Estado: strings.TrimSpace(p.Estado), Colonia: strings.TrimSpace(p.Colonia),
		Calle: strings.TrimSpace(p.Calle), Numero: strings.TrimSpace(p.Numero),
	}
	if d.ID == 0 {
		err = v.store.CrearProveedor(&d)
	} else {
		err = v.store.ActualizarProveedor(d)
	}
	if err != nil {
		return Prov{}, err
	}
	p.ID, p.Telefono, p.Correo = d.ID, d.Telefono, d.Correo
	return p, nil
}

// Borrar elimina un proveedor
func (v *Proveedores) Borrar(id int64) error {
	if !v.ses.admin() {
		return ErrPermiso
	}
	return v.store.BorrarProveedor(id)
}

// CP consulta un codigo postal y regresa su estado y colonias
func (v *Proveedores) CP(codigo string) (CPInfo, error) {
	if !v.ses.admin() {
		return CPInfo{}, ErrPermiso
	}
	i, err := cp.Buscar(strings.TrimSpace(codigo))
	if err != nil {
		return CPInfo{}, err
	}
	return CPInfo{CP: i.CP, Estado: i.Estado, Colonias: i.Colonias}, nil
}
