package export

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

// Word genera un .docx con el título, el resumen y las tablas
func Word(r Reporte) ([]byte, error) {
	var d strings.Builder

	parrafo(&d, r.Titulo, 36, true, "064E3B")
	parrafo(&d, "Periodo: "+r.Periodo, 22, false, "4B7D6D")
	parrafo(&d, "Generado: "+r.Generado, 18, false, "7A9E91")
	parrafo(&d, "", 12, false, "")

	// Resumen como tabla de 2 columnas.
	res := Tabla{Cols: []string{"Concepto", "Valor"}, Ancho: []float64{1, 1}}
	for _, kv := range r.Resumen {
		res.Filas = append(res.Filas, []any{kv[0], kv[1]})
	}
	parrafo(&d, "Resumen", 26, true, "0B6650")
	tablaWord(&d, res)

	for _, t := range r.Tablas {
		parrafo(&d, "", 12, false, "")
		parrafo(&d, t.Titulo, 26, true, "0B6650")
		tablaWord(&d, t)
	}

	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + d.String() +
		`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134" w:header="708" w:footer="708" w:gutter="0"/></w:sectPr></w:body></w:document>`

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	partes := []struct{ ruta, xml string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/document.xml", doc},
	}
	for _, p := range partes {
		w, err := z.Create(p.ruta)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(p.xml)); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// parrafo escribe un párrafo. tam va en medios puntos (24 = 12 pt)
func parrafo(d *strings.Builder, txt string, tam int, negrita bool, color string) {
	d.WriteString(`<w:p><w:pPr><w:spacing w:after="60"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"/>`)
	if negrita {
		d.WriteString(`<w:b/>`)
	}
	if color != "" {
		fmt.Fprintf(d, `<w:color w:val="%s"/>`, color)
	}
	fmt.Fprintf(d, `<w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, tam, xmlSeguro(txt))
}

// tablaWord escribe una tabla con encabezado verde y renglones alternados
func tablaWord(d *strings.Builder, t Tabla) {
	const total = 9638 // ancho útil de la hoja en "twips"
	suma := 0.0
	for i := range t.Cols {
		suma += anchoCol(t, i)
	}

	d.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders>
<w:top w:val="single" w:sz="4" w:color="CFE5DB"/><w:bottom w:val="single" w:sz="4" w:color="CFE5DB"/>
<w:insideH w:val="single" w:sz="4" w:color="CFE5DB"/></w:tblBorders>
<w:tblCellMar><w:left w:w="100" w:type="dxa"/><w:right w:w="100" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	for i := range t.Cols {
		fmt.Fprintf(d, `<w:gridCol w:w="%d"/>`, int(total*anchoCol(t, i)/suma))
	}
	d.WriteString(`</w:tblGrid>`)

	celda := func(txt string, ancho int, fondo, color string, negrita, der bool) {
		fmt.Fprintf(d, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, ancho)
		if fondo != "" {
			fmt.Fprintf(d, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, fondo)
		}
		d.WriteString(`</w:tcPr><w:p><w:pPr><w:spacing w:before="40" w:after="40"/>`)
		if der {
			d.WriteString(`<w:jc w:val="right"/>`)
		}
		d.WriteString(`</w:pPr><w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"/>`)
		if negrita {
			d.WriteString(`<w:b/>`)
		}
		if color != "" {
			fmt.Fprintf(d, `<w:color w:val="%s"/>`, color)
		}
		fmt.Fprintf(d, `<w:sz w:val="19"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p></w:tc>`, xmlSeguro(txt))
	}

	// Encabezado
	d.WriteString(`<w:tr><w:trPr><w:tblHeader/></w:trPr>`)
	for i, c := range t.Cols {
		der := len(t.Filas) > 0 && i < len(t.Filas[0]) && esNumero(t.Filas[0][i])
		celda(c, int(total*anchoCol(t, i)/suma), "0F9A74", "FFFFFF", true, der)
	}
	d.WriteString(`</w:tr>`)

	for f, fila := range t.Filas {
		fondo := ""
		if f%2 == 1 {
			fondo = "F0FAF5"
		}
		d.WriteString(`<w:tr>`)
		for i, v := range fila {
			celda(texto(v), int(total*anchoCol(t, i)/suma), fondo, "0F3D31", false, esNumero(v))
		}
		d.WriteString(`</w:tr>`)
	}
	if len(t.Filas) == 0 {
		d.WriteString(`<w:tr>`)
		celda("Sin datos en este periodo", total, "", "7A9E91", false, false)
		d.WriteString(`</w:tr>`)
	}
	d.WriteString(`</w:tbl>`)
}

func anchoCol(t Tabla, i int) float64 {
	if i < len(t.Ancho) && t.Ancho[i] > 0 {
		return t.Ancho[i]
	}
	return 1
}
