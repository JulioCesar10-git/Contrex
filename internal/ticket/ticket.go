// Package ticket arma el texto del ticket de venta para la impresora
package ticket

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Anchos comunes de impresoras termicas, en caracteres por renglon
const (
	Ancho58 = 32 // papel de 58 mm
	Ancho80 = 48 // papel de 80 mm
)

// Negocio son los datos que van en el encabezado y el pie
type Negocio struct {
	Nombre    string
	Direccion string
	Telefono  string
	RFC       string
	Mensaje   string
}

// Linea es un producto vendido
type Linea struct {
	Nombre   string
	Cant     int64
	Precio   int64
	Subtotal int64
}

// Venta son los datos de la venta que se imprime
type Venta struct {
	Folio  int64
	Fecha  string
	Cajero string
	Metodo string
	Total  int64
	Pagado int64
	Cambio int64
	Lineas []Linea
	Nota   string
}

// Texto arma el ticket completo, ancho = caracteres por renglon
func Texto(n Negocio, v Venta, ancho int) string {
	if ancho < 24 {
		ancho = Ancho58
	}
	var b strings.Builder
	sep := strings.Repeat("-", ancho)
	put := func(s string) { b.WriteString(s); b.WriteString("\n") }

	// ---- Encabezado ----
	for _, r := range partir(strings.ToUpper(n.Nombre), ancho) {
		put(centrar(r, ancho))
	}
	for _, r := range partir(n.Direccion, ancho) {
		put(centrar(r, ancho))
	}
	if n.Telefono != "" {
		put(centrar("Tel. "+n.Telefono, ancho))
	}
	if n.RFC != "" {
		put(centrar("RFC: "+strings.ToUpper(n.RFC), ancho))
	}
	put(sep)

	if v.Nota != "" {
		put(centrar("*** "+v.Nota+" ***", ancho))
		put(sep)
	}

	put(lados(fmt.Sprintf("Folio: %06d", v.Folio), v.Fecha, ancho))
	if v.Cajero != "" {
		put("Le atendió: " + cortar(v.Cajero, ancho-12))
	}
	put(sep)

	// ---- Productos ----
	for _, l := range v.Lineas {
		for _, r := range partir(l.Nombre, ancho) {
			put(r)
		}
		put(lados(fmt.Sprintf("  %d x %s", l.Cant, Pesos(l.Precio)), Pesos(l.Subtotal), ancho))
	}
	put(sep)

	// ---- Totales ----
	var piezas int64
	for _, l := range v.Lineas {
		piezas += l.Cant
	}
	put(fmt.Sprintf("Artículos: %d", piezas))
	put(lados("TOTAL", Pesos(v.Total), ancho))
	if v.Metodo == "tarjeta" {
		put(lados("Pago con tarjeta", Pesos(v.Pagado), ancho))
	} else {
		put(lados("Efectivo", Pesos(v.Pagado), ancho))
		put(lados("Cambio", Pesos(v.Cambio), ancho))
	}
	put(sep)

	// ---- Pie ----
	for _, r := range partir(n.Mensaje, ancho) {
		put(centrar(r, ancho))
	}
	put(centrar("Contrex · Punto de venta", ancho))
	b.WriteString("\n\n\n") // espacio para cortar el papel
	return b.String()
}

func Pesos(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	ent := fmt.Sprint(c / 100)
	for i := len(ent) - 3; i > 0; i -= 3 {
		ent = ent[:i] + "," + ent[i:]
	}
	return fmt.Sprintf("%s$%s.%02d", signo, ent, c%100)
}

// ---- Ayudantes de texto (cuentan letras, no bytes: "ñ" ocupa 1) ----

func largo(s string) int { return utf8.RuneCountInString(s) }

// cortar deja s en máximo n letras.
func cortar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// centrar pone espacios a la izquierda para centrar
func centrar(s string, ancho int) string {
	s = cortar(strings.TrimSpace(s), ancho)
	return strings.Repeat(" ", (ancho-largo(s))/2) + s
}

// lados pone izq a la izquierda y der pegado a la derecha
func lados(izq, der string, ancho int) string {
	izq = cortar(izq, ancho-largo(der)-1)
	esp := ancho - largo(izq) - largo(der)
	if esp < 1 {
		esp = 1
	}
	return izq + strings.Repeat(" ", esp) + der
}

// partir divide un texto largo en renglones, sin cortar palabras si se puede.
func partir(s string, ancho int) []string {
	var out []string
	act := ""
	for _, p := range strings.Fields(s) {
		for largo(p) > ancho {
			if act != "" {
				out, act = append(out, act), ""
			}
			out, p = append(out, cortar(p, ancho)), string([]rune(p)[ancho:])
		}
		switch {
		case act == "":
			act = p
		case largo(act)+1+largo(p) <= ancho:
			act += " " + p
		default:
			out, act = append(out, act), p
		}
	}
	if act != "" {
		out = append(out, act)
	}
	return out
}
