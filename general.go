package main

import (
	"strconv"
	"time"

	"contrex/internal/db"
)

// Servicio de la pantalla principal
type General struct {
	store *db.Store
	ses   *Sesion
}

type Resumen struct {
	Ventas   int64 `json:"ventas"`
	Ganancia int64 `json:"ganancia"`
	Tickets  int64 `json:"tickets"`
	Piezas   int64 `json:"piezas"`
}

type Vendido struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	Piezas int64  `json:"piezas"`
	Total  int64  `json:"total"`
}

type Tarea struct {
	ID    int64  `json:"id"`
	Texto string `json:"texto"`
	Fecha string `json:"fecha"`
	Hecha bool   `json:"hecha"`
}

const dia = "2006-01-02"

// Regresa los totales del dia de hoy
func (g *General) Hoy() (Resumen, error) {
	if !g.ses.admin() {
		return Resumen{}, ErrPermiso
	}
	r, err := g.store.ResumenDia(time.Now().Format(dia))
	return Resumen(r), err
}

// Regresa la ganancia de casa mes del año
func (g *General) Meses(anio int) ([]int64, error) {
	if !g.ses.admin() {
		return nil, ErrPermiso
	}
	return g.store.GananciaPorMes(strconv.Itoa(anio))
}

// Top 5 de los productos mas vendidos
func (g *General) Top() ([]Vendido, error) {
	if !g.ses.admin() {
		return nil, ErrPermiso
	}
	hoy := time.Now()
	inicio := time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.Local).Format(dia)

	vs, err := g.store.MasVendidos(inicio, 5)
	out := make([]Vendido, 0, len(vs))
	for _, v := range vs {
		out = append(out, Vendido(v))
	}
	return out, err
}

// Regresa todos los pendientes
func (g *General) Tareas() ([]Tarea, error) {
	if !g.ses.admin() {
		return nil, ErrPermiso
	}
	ts, err := g.store.Tareas()
	out := make([]Tarea, 0, len(ts))
	for _, t := range ts {
		out = append(out, Tarea(t))
	}
	return out, err
}

// Crea un pendiente para una fecha
func (g *General) AgregarTarea(texto, fecha string) (Tarea, error) {
	if !g.ses.admin() {
		return Tarea{}, ErrPermiso
	}
	t := db.Tarea{Texto: texto, Fecha: fecha}
	err := g.store.CrearTarea(&t)
	return Tarea(t), err
}

// Pone como hecha o pendiente la tarea
func (g *General) MarcarTarea(id int64, hecha bool) error {
	if !g.ses.admin() {
		return ErrPermiso
	}
	return g.store.MarcarTarea(id, hecha)
}

// Elimina la tarea
func (g *General) BorrarTarea(id int64) error {
	if !g.ses.admin() {
		return ErrPermiso
	}
	return g.store.BorrarTarea(id)
}
