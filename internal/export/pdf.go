package export

import (
	"bytes"
	"fmt"
	"strings"
)

// PDF genera un PDF tamaño carta
func PDF(r Reporte) ([]byte, error) {
	p := &pdfDoc{}
	p.nueva()

	p.texto(margen, p.y, r.Titulo, 18, true, verdeOsc)
	p.y -= 20
	p.texto(margen, p.y, "Periodo: "+r.Periodo, 10, false, gris)
	p.y -= 14
	p.texto(margen, p.y, "Generado: "+r.Generado, 8, false, gris)
	p.y -= 26

	// Resumen en cuadritos de 3 en 3.
	p.texto(margen, p.y, "Resumen", 12, true, verde)
	p.y -= 10
	anchoCaja := (anchoUtil - 20) / 3
	for i, kv := range r.Resumen {
		col := i % 3
		if col == 0 {
			p.espacio(44)
			p.y -= 40
		}
		x := margen + float64(col)*(anchoCaja+10)
		p.rect(x, p.y, anchoCaja, 36, menta)
		p.texto(x+10, p.y+22, kv[0], 8, false, gris)
		p.texto(x+10, p.y+8, kv[1], 12, true, verdeOsc)
	}
	p.y -= 28

	for _, t := range r.Tablas {
		p.espacio(60)
		p.texto(margen, p.y, t.Titulo, 12, true, verde)
		p.y -= 8
		p.tabla(t)
		p.y -= 22
	}
	return p.armar(), nil
}

// ---- Medidas (puntos: 72 = 1 pulgada). Hoja carta: 612 x 792 ----
const (
	anchoHoja = 612.0
	altoHoja  = 792.0
	margen    = 40.0
	anchoUtil = anchoHoja - 2*margen
	altoFila  = 18.0
)

type color [3]float64

var (
	verde    = color{0.06, 0.60, 0.45}
	verdeOsc = color{0.02, 0.31, 0.23}
	menta    = color{0.94, 0.98, 0.96}
	gris     = color{0.30, 0.49, 0.43}
	negro    = color{0.06, 0.24, 0.19}
	blanco   = color{1, 1, 1}
)

type pdfDoc struct {
	paginas []*bytes.Buffer
	act     *bytes.Buffer // página actual
	y       float64
}

func (p *pdfDoc) nueva() {
	p.act = &bytes.Buffer{}
	p.paginas = append(p.paginas, p.act)
	p.y = altoHoja - margen - 10
	// Número de página al pie.
	p.texto(anchoHoja-margen-60, 24, fmt.Sprintf("Contrex · Página %d", len(p.paginas)), 7, false, gris)
}

// espacio cambia de página si no caben
func (p *pdfDoc) espacio(alto float64) bool {
	if p.y-alto < margen {
		p.nueva()
		return true
	}
	return false
}

func (p *pdfDoc) rect(x, y, w, h float64, c color) {
	fmt.Fprintf(p.act, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n", c[0], c[1], c[2], x, y, w, h)
}

func (p *pdfDoc) texto(x, y float64, s string, tam float64, negrita bool, c color) {
	f := "F1"
	if negrita {
		f = "F2"
	}
	fmt.Fprintf(p.act, "BT %.3f %.3f %.3f rg /%s %.1f Tf %.2f %.2f Td (%s) Tj ET\n",
		c[0], c[1], c[2], f, tam, x, y, escapar(s))
}

// tabla dibuja encabezado verde y renglones alternados
func (p *pdfDoc) tabla(t Tabla) {
	anchos := make([]float64, len(t.Cols))
	suma := 0.0
	for i := range t.Cols {
		suma += anchoCol(t, i)
	}
	for i := range t.Cols {
		anchos[i] = anchoUtil * anchoCol(t, i) / suma
	}

	der := make([]bool, len(t.Cols))
	if len(t.Filas) > 0 {
		for i := range t.Cols {
			der[i] = i < len(t.Filas[0]) && esNumero(t.Filas[0][i])
		}
	}

	encabezado := func() {
		p.y -= altoFila
		p.rect(margen, p.y, anchoUtil, altoFila, verde)
		x := margen
		for i, c := range t.Cols {
			p.celda(x, anchos[i], c, 8, true, blanco, der[i])
			x += anchos[i]
		}
	}

	p.espacio(altoFila * 2)
	encabezado()
	for f, fila := range t.Filas {
		if p.espacio(altoFila) {
			encabezado()
		}
		p.y -= altoFila
		if f%2 == 1 {
			p.rect(margen, p.y, anchoUtil, altoFila, menta)
		}
		x := margen
		for i, v := range fila {
			if i < len(anchos) {
				p.celda(x, anchos[i], texto(v), 8, false, negro, esNumero(v))
				x += anchos[i]
			}
		}
	}
	if len(t.Filas) == 0 {
		p.y -= altoFila
		p.texto(margen+6, p.y+6, "Sin datos en este periodo", 8, false, gris)
	}
}

// celda escribe texto dentro de una columna, recortándolo si no cabe
func (p *pdfDoc) celda(x, ancho float64, s string, tam float64, negrita bool, c color, derecha bool) {
	max := ancho - 12
	for medir(s, tam) > max && len([]rune(s)) > 1 {
		r := []rune(s)
		s = string(r[:len(r)-2]) + "…"
	}
	tx := x + 6
	if derecha {
		tx = x + ancho - 6 - medir(s, tam)
	}
	p.texto(tx, p.y+6, s, tam, negrita, c)
}

// medir calcula aproximadamente el ancho de un texto en Helvetica
func medir(s string, tam float64) float64 {
	w := 0.0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r == '$':
			w += 556
		case r == ',' || r == '.' || r == ' ' || r == ':' || r == '/':
			w += 278
		case r >= 'A' && r <= 'Z':
			w += 667
		case r == 'i' || r == 'l' || r == 'j' || r == 'í':
			w += 222
		case r == 'm' || r == 'w' || r == 'M' || r == 'W':
			w += 833
		default:
			w += 540
		}
	}
	return w * tam / 1000
}

// escapar prepara el texto para el PDF

func escapar(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteByte(byte(r))
		case r == '…':
			b.WriteByte(0x85)
		case r == '·':
			b.WriteByte(0xB7)
		case r < 256:
			b.WriteByte(byte(r)) // Latin-1 coincide con WinAnsi en acentos y ñ
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

// armar escribe todos los objetos del PDF y la tabla xref
func (p *pdfDoc) armar() []byte {
	var out bytes.Buffer
	var pos []int // byte donde empieza cada objeto

	obj := func(contenido string) {
		pos = append(pos, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(pos), contenido)
	}

	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	n := len(p.paginas)
	// Objetos: 1 catálogo, 2 páginas, 3-4 fuentes
	var kids strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&kids, "%d 0 R ", 5+i*2)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), n))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, pg := range p.paginas {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] "+
			"/Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			anchoHoja, altoHoja, 6+i*2))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", pg.Len()+1, pg.String()))
	}

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(pos)+1)
	for _, b := range pos {
		fmt.Fprintf(&out, "%010d 00000 n \n", b)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(pos)+1, xref)
	return out.Bytes()
}
