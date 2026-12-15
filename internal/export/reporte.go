package export

import (
	"fmt"
	"strings"
)

type Dinero int64

type Reporte struct {
	Titulo   string
	Periodo  string
	Generado string
	Resumen  [][2]string
	Tablas   []Tabla
}

// Tabla es una tabla con encabezados
type Tabla struct {
	Titulo string
	Cols   []string
	Ancho  []float64
	Filas  [][]any
}

// Pesos convierte centavos a texto
func Pesos(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	ent := fmt.Sprint(c / 100)
	var b strings.Builder
	for i, r := range ent {
		if i > 0 && (len(ent)-i)%3 == 0 {
			b.WriteRune(',')
		}
		b.WriteRune(r)
	}
	return fmt.Sprintf("%s$%s.%02d", signo, b.String(), c%100)
}

// texto convierte cualquier celda a texto para mostrarla
func texto(v any) string {
	switch x := v.(type) {
	case Dinero:
		return Pesos(int64(x))
	case string:
		return x
	default:
		return fmt.Sprint(x)
	}
}

// esNumero dice si la celda va alineada a la derecha
func esNumero(v any) bool {
	switch v.(type) {
	case Dinero, int, int64:
		return true
	}
	return false
}

// xmlSeguro escapa &, <, > y comillas para meter texto dentro de XML
func xmlSeguro(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
