package export

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

// Excel genera un .xlsx
func Excel(r Reporte) ([]byte, error) {
	var hojas []string // XML de cada hoja
	var nombres []string

	// ---- Hoja de resumen ----
	var res strings.Builder
	fila := 1
	celdaTxt(&res, fila, 1, r.Titulo, 3)
	fila++
	celdaTxt(&res, fila, 1, "Periodo: "+r.Periodo, 0)
	fila++
	celdaTxt(&res, fila, 1, "Generado: "+r.Generado, 0)
	fila += 2
	for _, kv := range r.Resumen {
		celdaTxt(&res, fila, 1, kv[0], 1)
		celdaTxt(&res, fila, 2, kv[1], 0)
		fila++
	}
	hojas = append(hojas, hoja(res.String(), []float64{24, 22}))
	nombres = append(nombres, "Resumen")

	// ---- Una hoja por tabla ----
	for _, t := range r.Tablas {
		var b strings.Builder
		for c, col := range t.Cols {
			celdaTxt(&b, 1, c+1, col, 1)
		}
		for i, f := range t.Filas {
			for c, v := range f {
				switch x := v.(type) {
				case Dinero:
					celdaNum(&b, i+2, c+1, fmt.Sprintf("%.2f", float64(x)/100), 2)
				case int64:
					celdaNum(&b, i+2, c+1, fmt.Sprint(x), 0)
				case int:
					celdaNum(&b, i+2, c+1, fmt.Sprint(x), 0)
				default:
					celdaTxt(&b, i+2, c+1, texto(v), 0)
				}
			}
		}
		anchos := make([]float64, len(t.Cols))
		for c := range anchos {
			anchos[c] = 14
			if c < len(t.Ancho) {
				anchos[c] = 6 + t.Ancho[c]*4
			}
		}
		hojas = append(hojas, hoja(b.String(), anchos))
		nombres = append(nombres, nombreHoja(t.Titulo))
	}

	// ---- Armar el ZIP ----
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(ruta, contenido string) error {
		w, err := z.Create(ruta)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(contenido))
		return err
	}

	var ct, libro, rels strings.Builder
	ct.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	libro.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	rels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)

	for i := range hojas {
		n := i + 1
		fmt.Fprintf(&ct, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		fmt.Fprintf(&libro, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlSeguro(nombres[i]), n, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, n, n)
		if err := add(fmt.Sprintf("xl/worksheets/sheet%d.xml", n), hojas[i]); err != nil {
			return nil, err
		}
	}
	fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, len(hojas)+1)
	ct.WriteString(`</Types>`)
	libro.WriteString(`</sheets></workbook>`)
	rels.WriteString(`</Relationships>`)

	partes := []struct{ ruta, xml string }{
		{"[Content_Types].xml", ct.String()},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", libro.String()},
		{"xl/_rels/workbook.xml.rels", rels.String()},
		{"xl/styles.xml", estilosExcel},
	}
	for _, p := range partes {
		if err := add(p.ruta, p.xml); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Estilos
const estilosExcel = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<numFmts count="1"><numFmt numFmtId="164" formatCode="&quot;$&quot;#,##0.00"/></numFmts>
<fonts count="3">
<font><sz val="11"/><name val="Calibri"/></font>
<font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font>
<font><b/><sz val="16"/><color rgb="FF064E3B"/><name val="Calibri"/></font>
</fonts>
<fills count="3">
<fill><patternFill patternType="none"/></fill>
<fill><patternFill patternType="gray125"/></fill>
<fill><patternFill patternType="solid"><fgColor rgb="FF0F9A74"/><bgColor indexed="64"/></patternFill></fill>
</fills>
<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>
<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
<cellXfs count="4">
<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>
<xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/>
<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
<xf numFmtId="0" fontId="2" fillId="0" borderId="0" xfId="0" applyFont="1"/>
</cellXfs>
<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>
</styleSheet>`

// hoja envuelve las celdas en el XML de una hoja, con anchos de columna
func hoja(celdas string, anchos []float64) string {
	var cols strings.Builder
	for i, a := range anchos {
		fmt.Fprintf(&cols, `<col min="%d" max="%d" width="%.1f" customWidth="1"/>`, i+1, i+1, a)
	}
	// Las celdas vienen agrupadas por fila gracias a filas()
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cols>` + cols.String() +
		`</cols><sheetData>` + filas(celdas) + `</sheetData></worksheet>`
}

// Las celdas se escriben con una marca "@fila|" para luego agruparlas en <row>.
func celdaTxt(b *strings.Builder, f, c int, v string, estilo int) {
	fmt.Fprintf(b, "@%d|<c r=\"%s%d\" t=\"inlineStr\" s=\"%d\"><is><t xml:space=\"preserve\">%s</t></is></c>\n", f, col(c), f, estilo, xmlSeguro(v))
}

func celdaNum(b *strings.Builder, f, c int, v string, estilo int) {
	fmt.Fprintf(b, "@%d|<c r=\"%s%d\" s=\"%d\"><v>%s</v></c>\n", f, col(c), f, estilo, v)
}

// filas agrupa las celdas marcadas en row
func filas(celdas string) string {
	var out strings.Builder
	actual := ""
	for _, ln := range strings.Split(strings.TrimSpace(celdas), "\n") {
		if ln == "" {
			continue
		}
		i := strings.Index(ln, "|")
		f, celda := ln[1:i], ln[i+1:]
		if f != actual {
			if actual != "" {
				out.WriteString("</row>")
			}
			out.WriteString(`<row r="`)
			out.WriteString(f)
			out.WriteString(`">`)
			actual = f
		}
		out.WriteString(celda)
	}
	if actual != "" {
		out.WriteString("</row>")
	}
	return out.String()
}

func col(n int) string {
	s := ""
	for n > 0 {
		n--
		s = string(rune('A'+n%26)) + s
		n /= 26
	}
	return s
}

// nombreHoja limpia el nombre
func nombreHoja(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`:\/?*[]`, r) {
			return '-'
		}
		return r
	}, s)
	if r := []rune(s); len(r) > 31 {
		s = string(r[:31])
	}
	if s == "" {
		s = "Hoja"
	}
	return s
}
