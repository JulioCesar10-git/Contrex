package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"contrex/internal/db"
	"contrex/internal/export"
)

var (
	ErrRango   = errors.New("revisa las fechas: usa AAAA-MM-DD y que 'desde' no sea después de 'hasta'")
	ErrFormato = errors.New("formato no válido: usa word, pdf o excel")
)

var mesesNom = []string{"ENERO", "FEBRERO", "MARZO", "ABRIL", "MAYO", "JUNIO", "JULIO",
	"AGOSTO", "SEPTIEMBRE", "OCTUBRE", "NOVIEMBRE", "DICIEMBRE"}

// Ventas es el servicio de la sección Ventas (solo admin)
type Ventas struct {
	store *db.Store
	ses   *Sesion
}

// ---- Lo que recibe React ----

type VMes struct {
	Nombre   string `json:"nombre"` // VENTAS_DICIEMBRE_2026
	Desde    string `json:"desde"`  // 2026-12-01
	Hasta    string `json:"hasta"`  // 2026-12-31
	Ultima   string `json:"ultima"` // fecha de la última venta
	Tickets  int64  `json:"tickets"`
	Piezas   int64  `json:"piezas"`
	Total    int64  `json:"total"`
	Ganancia int64  `json:"ganancia"`
}

type VTicket struct {
	ID        int64  `json:"id"`
	Fecha     string `json:"fecha"`
	Cajero    string `json:"cajero"`
	Metodo    string `json:"metodo"`
	Piezas    int64  `json:"piezas"`
	Total     int64  `json:"total"`
	Cancelada bool   `json:"cancelada"`
}

type VProd struct {
	ID        int64  `json:"id"`
	Nombre    string `json:"nombre"`
	Categoria string `json:"categoria"`
	Piezas    int64  `json:"piezas"`
	Total     int64  `json:"total"`
	Ganancia  int64  `json:"ganancia"`
}

// VPeriodo es todo el detalle de un reporte.
type VPeriodo struct {
	Nombre     string    `json:"nombre"`
	Desde      string    `json:"desde"`
	Hasta      string    `json:"hasta"`
	Tickets    []VTicket `json:"tickets"`
	Productos  []VProd   `json:"productos"`
	NTickets   int64     `json:"nTickets"` // sin contar cancelados
	Cancelados int64     `json:"cancelados"`
	Piezas     int64     `json:"piezas"`
	Total      int64     `json:"total"`
	Ganancia   int64     `json:"ganancia"`
	Efectivo   int64     `json:"efectivo"`
	Tarjeta    int64     `json:"tarjeta"`
}

type VLinea struct {
	Nombre   string `json:"nombre"`
	Cant     int64  `json:"cant"`
	Precio   int64  `json:"precio"`
	Subtotal int64  `json:"subtotal"`
}

type VDetalle struct {
	Ticket VTicket  `json:"ticket"`
	Pagado int64    `json:"pagado"`
	Cambio int64    `json:"cambio"`
	Lineas []VLinea `json:"lineas"`
}

// ---- Métodos ----

// Meses regresa un reporte por cada mes que tenga ventas
func (v *Ventas) Meses() ([]VMes, error) {
	if !v.ses.admin() {
		return nil, ErrPermiso
	}
	ms, err := v.store.Meses()
	out := make([]VMes, 0, len(ms))
	for _, m := range ms {
		ini, _ := time.Parse("2006-01", m.Mes)
		fin := ini.AddDate(0, 1, -1) // ultimo día del mes
		out = append(out, VMes{
			Nombre: nombreMes(ini), Desde: ini.Format(dia), Hasta: fin.Format(dia), Ultima: m.Ultima,
			Tickets: m.Tickets, Piezas: m.Piezas, Total: m.Total, Ganancia: m.Ganancia,
		})
	}
	return out, err
}

// Periodo regresa el detalle de las ventas entre dos fechas
func (v *Ventas) Periodo(desde, hasta string) (VPeriodo, error) {
	if !v.ses.admin() {
		return VPeriodo{}, ErrPermiso
	}
	d, h, err := rango(desde, hasta)
	if err != nil {
		return VPeriodo{}, err
	}

	ts, err := v.store.Tickets(desde, hasta)
	if err != nil {
		return VPeriodo{}, err
	}
	ps, err := v.store.Vendidos(desde, hasta)
	if err != nil {
		return VPeriodo{}, err
	}

	p := VPeriodo{
		Nombre: nombrePeriodo(d, h), Desde: desde, Hasta: hasta,
		Tickets: make([]VTicket, 0, len(ts)), Productos: make([]VProd, 0, len(ps)),
	}
	for _, t := range ts {
		p.Tickets = append(p.Tickets, VTicket(t))
		if t.Cancelada {
			p.Cancelados++
			continue
		}
		p.NTickets++
		if t.Metodo == "tarjeta" {
			p.Tarjeta += t.Total
		} else {
			p.Efectivo += t.Total
		}
	}
	for _, x := range ps {
		p.Productos = append(p.Productos, VProd(x))
		p.Piezas += x.Piezas
		p.Total += x.Total
		p.Ganancia += x.Ganancia
	}
	return p, nil
}

// Ticket regresa un ticket con sus productos
func (v *Ventas) Ticket(id int64) (VDetalle, error) {
	if !v.ses.admin() {
		return VDetalle{}, ErrPermiso
	}
	t, err := v.store.TicketPorID(id)
	if err != nil {
		return VDetalle{}, err
	}
	venta, err := v.store.Venta(id)
	if err != nil {
		return VDetalle{}, err
	}
	ls, err := v.store.Lineas(id)
	if err != nil {
		return VDetalle{}, err
	}

	d := VDetalle{Ticket: VTicket(t), Pagado: venta.PagadoCentavos, Cambio: venta.CambioCentavos,
		Lineas: make([]VLinea, 0, len(ls))}
	for _, l := range ls {
		d.Lineas = append(d.Lineas, VLinea(l))
	}
	return d, nil
}

// Cancelar anula una venta y regresa sus piezas al inventario
func (v *Ventas) Cancelar(id int64) error {
	if !v.ses.admin() {
		return ErrPermiso
	}
	if hay, err := v.store.TieneDevoluciones(id); err != nil {
		return err
	} else if hay {
		return ErrConDevolucion
	}
	return v.store.CancelarVenta(id)
}

// Exportar guarda el reporte del periodo en Documentos/Contrex y regresa la ruta
// formato: "word", "pdf" o "excel"
func (v *Ventas) Exportar(desde, hasta, formato string) (string, error) {
	p, err := v.Periodo(desde, hasta) // ya revisa permisos y fechas
	if err != nil {
		return "", err
	}
	r := armarReporte(p)

	var datos []byte
	var ext string
	switch formato {
	case "word":
		datos, err = export.Word(r)
		ext = ".docx"
	case "excel":
		datos, err = export.Excel(r)
		ext = ".xlsx"
	case "pdf":
		datos, err = export.PDF(r)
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
	ruta := filepath.Join(dir, p.Nombre+ext)
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		return "", fmt.Errorf("no se pudo guardar el archivo: %w", err)
	}
	return ruta, nil
}

// Abrir abre un archivo exportado con el programa del sistema
func (v *Ventas) Abrir(ruta string) error {
	if !v.ses.admin() {
		return ErrPermiso
	}
	dir, err := carpeta()
	if err != nil {
		return err
	}
	if filepath.Dir(filepath.Clean(ruta)) != dir {
		return errors.New("solo se pueden abrir los reportes exportados")
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", ruta)
	case "darwin":
		cmd = exec.Command("open", ruta)
	default: // Linux
		cmd = exec.Command("xdg-open", ruta)
	}
	return cmd.Start()
}

// ---- Ayudantes ----

// rango valida las dos fechas
func rango(desde, hasta string) (time.Time, time.Time, error) {
	d, err1 := time.Parse(dia, desde)
	h, err2 := time.Parse(dia, hasta)
	if err1 != nil || err2 != nil || d.After(h) {
		return d, h, ErrRango
	}
	return d, h, nil
}

func nombreMes(t time.Time) string {
	return fmt.Sprintf("VENTAS_%s_%d", mesesNom[t.Month()-1], t.Year())
}

// nombrePeriodo: si es un mes completo usa nombreMes; si no, las dos fechas
func nombrePeriodo(d, h time.Time) string {
	if d.Day() == 1 && h.Equal(d.AddDate(0, 1, -1)) {
		return nombreMes(d)
	}
	if d.Equal(h) {
		return "VENTAS_" + d.Format("02-01-2006")
	}
	return "VENTAS_" + d.Format("02-01-2006") + "_AL_" + h.Format("02-01-2006")
}

// carpeta regresa y crea la carpeta donde se guardan los reportes
func carpeta() (string, error) {
	casa, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	base := filepath.Join(casa, "Documentos")
	if _, err := os.Stat(base); err != nil {
		base = filepath.Join(casa, "Documents")
	}
	dir := filepath.Join(base, "Contrex")
	return dir, os.MkdirAll(dir, 0o755)
}

// armarReporte convierte el periodo al formato del paquete export
func armarReporte(p VPeriodo) export.Reporte {
	fecha := func(s string) string {
		if t, err := time.Parse(dia, s); err == nil {
			return t.Format("02/01/2006")
		}
		return s
	}
	promedio := int64(0)
	if p.NTickets > 0 {
		promedio = p.Total / p.NTickets
	}

	r := export.Reporte{
		Titulo:   p.Nombre,
		Periodo:  fecha(p.Desde) + " al " + fecha(p.Hasta),
		Generado: time.Now().Format("02/01/2006 15:04"),
		Resumen: [][2]string{
			{"Tickets", fmt.Sprint(p.NTickets)},
			{"Piezas vendidas", fmt.Sprint(p.Piezas)},
			{"Total vendido", export.Pesos(p.Total)},
			{"Ganancia", export.Pesos(p.Ganancia)},
			{"Efectivo", export.Pesos(p.Efectivo)},
			{"Tarjeta", export.Pesos(p.Tarjeta)},
			{"Ticket promedio", export.Pesos(promedio)},
			{"Cancelados", fmt.Sprint(p.Cancelados)},
		},
	}

	prods := export.Tabla{
		Titulo: "Productos vendidos",
		Cols:   []string{"Producto", "Categoría", "Piezas", "Total", "Ganancia"},
		Ancho:  []float64{3.2, 1.8, 0.9, 1.3, 1.3},
	}
	for _, x := range p.Productos {
		cat := x.Categoria
		if cat == "" {
			cat = "Otros"
		}
		prods.Filas = append(prods.Filas, []any{x.Nombre, cat, x.Piezas, export.Dinero(x.Total), export.Dinero(x.Ganancia)})
	}

	tickets := export.Tabla{
		Titulo: "Tickets",
		Cols:   []string{"Folio", "Fecha", "Cajero", "Pago", "Piezas", "Total"},
		Ancho:  []float64{0.8, 1.9, 2.2, 1.1, 0.9, 1.3},
	}
	for _, t := range p.Tickets {
		pago := strings.ToUpper(t.Metodo[:1]) + t.Metodo[1:]
		if t.Cancelada {
			pago = "CANCELADA"
		}
		f := t.Fecha
		if x, err := time.Parse("2006-01-02 15:04:05", t.Fecha); err == nil {
			f = x.Format("02/01/2006 15:04")
		}
		tickets.Filas = append(tickets.Filas, []any{fmt.Sprintf("#%d", t.ID), f, t.Cajero, pago, t.Piezas, export.Dinero(t.Total)})
	}

	r.Tablas = []export.Tabla{prods, tickets}
	return r
}
