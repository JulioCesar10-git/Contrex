package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"contrex/internal/db"
	"contrex/internal/export"
)

// Reportes es el servicio de la seccion Reportes
type Reportes struct {
	store *db.Store
	ses   *Sesion
}

// ---- Lo que recibe React ----

type RDia struct {
	Dia      string `json:"dia"`
	Tickets  int64  `json:"tickets"`
	Total    int64  `json:"total"`
	Ganancia int64  `json:"ganancia"`
}

type RHora struct {
	Hora    int   `json:"hora"`
	Tickets int64 `json:"tickets"`
	Total   int64 `json:"total"`
}

type RGrupo struct {
	Nombre   string `json:"nombre"`
	Tickets  int64  `json:"tickets"`
	Piezas   int64  `json:"piezas"`
	Total    int64  `json:"total"`
	Ganancia int64  `json:"ganancia"`
}

type RDormido struct {
	Nombre    string `json:"nombre"`
	Categoria string `json:"categoria"`
	Stock     int64  `json:"stock"`
	Valor     int64  `json:"valor"`
}

// Lo que muestra la pestaña de analisis
type RAnalisis struct {
	Nombre     string     `json:"nombre"`
	Desde      string     `json:"desde"`
	Hasta      string     `json:"hasta"`
	Total      int64      `json:"total"`
	Ganancia   int64      `json:"ganancia"`
	Tickets    int64      `json:"tickets"`
	Piezas     int64      `json:"piezas"`
	Efectivo   int64      `json:"efectivo"`
	Tarjeta    int64      `json:"tarjeta"`
	Dias       []RDia     `json:"dias"`
	Horas      []RHora    `json:"horas"`
	Categorias []RGrupo   `json:"categorias"`
	Cajeros    []RGrupo   `json:"cajeros"`
	Dormidos   []RDormido `json:"dormidos"`
}

// Lo que vendio un cajero en un día
type RMov struct {
	Tickets    int64      `json:"tickets"`
	Efectivo   int64      `json:"efectivo"`
	Tarjeta    int64      `json:"tarjeta"`
	Cancelados int64      `json:"cancelados"`
	Entradas   int64      `json:"entradas"`
	Salidas    int64      `json:"salidas"`
	Abrio      string     `json:"abrio"`
	Fondo      int64      `json:"fondo"`
	Movs       []RMovCaja `json:"movs"`
}

// Lo que manda React para guardar un corte
type RCorteForm struct {
	UsuarioID int64  `json:"usuarioId"`
	Fecha     string `json:"fecha"`
	Fondo     int64  `json:"fondo"`
	Contado   int64  `json:"contado"`
	Notas     string `json:"notas"`
}

type RCorte struct {
	ID         int64  `json:"id"`
	Cajero     string `json:"cajero"`
	Fecha      string `json:"fecha"`
	Fondo      int64  `json:"fondo"`
	Efectivo   int64  `json:"efectivo"`
	Tarjeta    int64  `json:"tarjeta"`
	Tickets    int64  `json:"tickets"`
	Contado    int64  `json:"contado"`
	Diferencia int64  `json:"diferencia"`
	Notas      string `json:"notas"`
	Entradas   int64  `json:"entradas"`
	Salidas    int64  `json:"salidas"`
}

// ---- Analisis ----

// Analisis junta todas las consultas del periodo en una sola respuesta
func (r *Reportes) Analisis(desde, hasta string) (RAnalisis, error) {
	if !r.ses.admin() {
		return RAnalisis{}, ErrPermiso
	}
	d, h, err := rango(desde, hasta)
	if err != nil {
		return RAnalisis{}, err
	}

	a := RAnalisis{
		Nombre: strings.Replace(nombrePeriodo(d, h), "VENTAS_", "REPORTE_", 1),
		Desde:  desde, Hasta: hasta,
		Dias: []RDia{}, Horas: []RHora{}, Categorias: []RGrupo{}, Cajeros: []RGrupo{}, Dormidos: []RDormido{},
	}

	dias, err := r.store.VentasPorDia(desde, hasta)
	if err != nil {
		return a, err
	}
	for _, x := range dias {
		a.Dias = append(a.Dias, RDia(x))
		a.Tickets += x.Tickets
		a.Total += x.Total
		a.Ganancia += x.Ganancia
	}

	horas, err := r.store.VentasPorHora(desde, hasta)
	if err != nil {
		return a, err
	}
	for _, x := range horas {
		a.Horas = append(a.Horas, RHora(x))
	}

	cats, err := r.store.VentasPorCategoria(desde, hasta)
	if err != nil {
		return a, err
	}
	for _, x := range cats {
		a.Categorias = append(a.Categorias, RGrupo(x))
		a.Piezas += x.Piezas
	}

	cajs, err := r.store.VentasPorCajero(desde, hasta)
	if err != nil {
		return a, err
	}
	for _, x := range cajs {
		a.Cajeros = append(a.Cajeros, RGrupo(x))
	}

	dorm, err := r.store.Dormidos(desde, hasta)
	if err != nil {
		return a, err
	}
	for _, x := range dorm {
		a.Dormidos = append(a.Dormidos, RDormido(x))
	}

	// Efectivo y tarjeta salen de los tickets
	ts, err := r.store.Tickets(desde, hasta)
	if err != nil {
		return a, err
	}
	for _, t := range ts {
		if t.Cancelada {
			continue
		}
		if t.Metodo == "tarjeta" {
			a.Tarjeta += t.Total
		} else {
			a.Efectivo += t.Total
		}
	}
	return a, nil
}

// Exportar guarda el análisis en Word, PDF o Excel
func (r *Reportes) Exportar(desde, hasta, formato string) (string, error) {
	a, err := r.Analisis(desde, hasta)
	if err != nil {
		return "", err
	}
	return escribirReporte(reporteAnalisis(a), a.Nombre, formato)
}

// ---- Corte de caja ----

// Movimientos calcula lo que vendio un cajero en un día (antes de hacer el corte)
func (r *Reportes) Movimientos(usuarioID int64, dia string) (RMov, error) {
	if !r.ses.admin() {
		return RMov{}, ErrPermiso
	}
	if _, err := time.Parse("2006-01-02", dia); err != nil {
		return RMov{}, ErrRango
	}
	m, err := r.store.MovimientosDia(usuarioID, dia)
	if err != nil {
		return RMov{}, err
	}
	out := RMov{Tickets: m.Tickets, Efectivo: m.Efectivo, Tarjeta: m.Tarjeta, Cancelados: m.Cancelados,
		Entradas: m.Entradas, Salidas: m.Salidas, Movs: []RMovCaja{}}

	ap, err := r.store.AperturaDe(usuarioID, dia)
	if err != nil {
		return out, err
	}
	if ap != nil {
		out.Abrio, out.Fondo = ap.Hora, ap.Fondo
	}
	ms, err := r.store.MovsCaja(usuarioID, dia)
	for _, x := range ms {
		out.Movs = append(out.Movs, RMovCaja{ID: x.ID, Hora: x.Fecha[11:16], Tipo: x.Tipo, Monto: x.Monto, Motivo: x.Motivo})
	}
	return out, err
}

// GuardarCorte registra el corte
func (r *Reportes) GuardarCorte(f RCorteForm) (RCorte, error) {
	if !r.ses.admin() {
		return RCorte{}, ErrPermiso
	}
	if _, err := time.Parse("2006-01-02", f.Fecha); err != nil {
		return RCorte{}, ErrRango
	}
	c := db.Corte{UsuarioID: f.UsuarioID, Fecha: f.Fecha, Fondo: f.Fondo, Contado: f.Contado,
		Notas: f.Notas, HechoPor: r.ses.id()}
	if err := r.store.GuardarCorte(&c); err != nil {
		return RCorte{}, err
	}
	return aRCorte(c), nil
}

// Cortes regresa el historial
func (r *Reportes) Cortes() ([]RCorte, error) {
	if !r.ses.admin() {
		return nil, ErrPermiso
	}
	cs, err := r.store.Cortes(60)
	out := make([]RCorte, 0, len(cs))
	for _, c := range cs {
		out = append(out, aRCorte(c))
	}
	return out, err
}

func aRCorte(c db.Corte) RCorte {
	return RCorte{ID: c.ID, Cajero: c.Cajero, Fecha: c.Fecha, Fondo: c.Fondo, Efectivo: c.Efectivo,
		Tarjeta: c.Tarjeta, Entradas: c.Entradas, Salidas: c.Salidas, Tickets: c.Tickets,
		Contado: c.Contado, Diferencia: c.Diferencia, Notas: c.Notas}
}

// ---- Exportacion ----

// Genera el archivo en el formato pedido
func escribirReporte(rep export.Reporte, nombre, formato string) (string, error) {
	var datos []byte
	var err error
	var ext string
	switch formato {
	case "word":
		datos, err = export.Word(rep)
		ext = ".docx"
	case "excel":
		datos, err = export.Excel(rep)
		ext = ".xlsx"
	case "pdf":
		datos, err = export.PDF(rep)
		ext = ".pdf"
	default:
		return "", ErrFormato
	}
	if err != nil {
		return "", err
	}
	dir, err := carpeta()
	if err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, nombre+ext)
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		return "", fmt.Errorf("no se pudo guardar el archivo: %w", err)
	}
	return ruta, nil
}

func reporteAnalisis(a RAnalisis) export.Reporte {
	fecha := func(s string) string {
		if t, err := time.Parse(dia, s); err == nil {
			return t.Format("02/01/2006")
		}
		return s
	}
	margen, promedio := "0%", int64(0)
	if a.Total > 0 {
		margen = fmt.Sprintf("%.1f%%", float64(a.Ganancia)*100/float64(a.Total))
	}
	if a.Tickets > 0 {
		promedio = a.Total / a.Tickets
	}

	rep := export.Reporte{
		Titulo:   a.Nombre,
		Periodo:  fecha(a.Desde) + " al " + fecha(a.Hasta),
		Generado: time.Now().Format("02/01/2006 15:04"),
		Resumen: [][2]string{
			{"Total vendido", export.Pesos(a.Total)},
			{"Ganancia", export.Pesos(a.Ganancia)},
			{"Margen", margen},
			{"Tickets", fmt.Sprint(a.Tickets)},
			{"Ticket promedio", export.Pesos(promedio)},
			{"Piezas", fmt.Sprint(a.Piezas)},
			{"Efectivo", export.Pesos(a.Efectivo)},
			{"Tarjeta", export.Pesos(a.Tarjeta)},
		},
	}

	tDias := export.Tabla{Titulo: "Ventas por día", Cols: []string{"Día", "Tickets", "Total", "Ganancia"}, Ancho: []float64{2, 1, 1.4, 1.4}}
	for _, x := range a.Dias {
		tDias.Filas = append(tDias.Filas, []any{fecha(x.Dia), x.Tickets, export.Dinero(x.Total), export.Dinero(x.Ganancia)})
	}

	grupo := func(titulo, col string, gs []RGrupo) export.Tabla {
		t := export.Tabla{Titulo: titulo, Cols: []string{col, "Tickets", "Piezas", "Total", "% del total"}, Ancho: []float64{2.6, 1, 1, 1.4, 1.1}}
		for _, g := range gs {
			pct := "0%"
			if a.Total > 0 {
				pct = fmt.Sprintf("%.1f%%", float64(g.Total)*100/float64(a.Total))
			}
			t.Filas = append(t.Filas, []any{g.Nombre, g.Tickets, g.Piezas, export.Dinero(g.Total), pct})
		}
		return t
	}

	tHoras := export.Tabla{Titulo: "Ventas por hora", Cols: []string{"Hora", "Tickets", "Total"}, Ancho: []float64{2, 1, 1.4}}
	for _, x := range a.Horas {
		if x.Tickets > 0 {
			tHoras.Filas = append(tHoras.Filas, []any{fmt.Sprintf("%02d:00 - %02d:59", x.Hora, x.Hora), x.Tickets, export.Dinero(x.Total)})
		}
	}

	tDorm := export.Tabla{Titulo: "Productos sin ventas en el periodo", Cols: []string{"Producto", "Categoría", "Stock", "Dinero detenido"}, Ancho: []float64{3, 1.8, 0.9, 1.5}}
	for _, x := range a.Dormidos {
		tDorm.Filas = append(tDorm.Filas, []any{x.Nombre, x.Categoria, x.Stock, export.Dinero(x.Valor)})
	}

	rep.Tablas = []export.Tabla{tDias, grupo("Ventas por categoría", "Categoría", a.Categorias),
		grupo("Ventas por cajero", "Cajero", a.Cajeros), tHoras, tDorm}
	return rep
}
