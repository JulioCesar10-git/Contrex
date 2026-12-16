package db

// Consultas para la sección Reportes

// Filtro comun
const enPeriodo = ` WHERE v.cancelada = 0 AND substr(v.fecha, 1, 10) BETWEEN ? AND ?`

// PorDia es un renglon de la grafica de ventas por día
type PorDia struct {
	Dia      string // AAAA-MM-DD
	Tickets  int64
	Total    int64
	Ganancia int64
}

// PorHora son las ventas de una hora del día (0 a 23)
type PorHora struct {
	Hora    int
	Tickets int64
	Total   int64
}

// PorGrupo sirve para "por categoría" y "por cajero"
type PorGrupo struct {
	Nombre   string
	Tickets  int64
	Piezas   int64
	Total    int64
	Ganancia int64
}

// Dormido es un producto con stock que no se vendió en el periodo
type Dormido struct {
	Nombre    string
	Categoria string
	Stock     int64
	Valor     int64
}

// VentasPorDia regresa los días que tuvieron ventas, en orden
func (s *Store) VentasPorDia(desde, hasta string) ([]PorDia, error) {
	filas, err := s.conn.Query(`
		SELECT substr(v.fecha, 1, 10) AS dia,
		       COUNT(DISTINCT v.id),
		       SUM(d.subtotal_centavos),
		       SUM(d.subtotal_centavos - d.cantidad * p.costo_centavos)`+unir+enPeriodo+`
		GROUP BY dia ORDER BY dia`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var out []PorDia
	for filas.Next() {
		var x PorDia
		if err := filas.Scan(&x.Dia, &x.Tickets, &x.Total, &x.Ganancia); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, filas.Err()
}

// VentasPorHora regresa siempre 24 renglones (de las 0 a las 23 h)
func (s *Store) VentasPorHora(desde, hasta string) ([]PorHora, error) {
	horas := make([]PorHora, 24)
	for i := range horas {
		horas[i].Hora = i
	}
	filas, err := s.conn.Query(`
		SELECT CAST(substr(v.fecha, 12, 2) AS INTEGER) AS h, COUNT(*), SUM(v.total_centavos)
		FROM ventas v`+enPeriodo+`
		GROUP BY h`, desde, hasta)
	if err != nil {
		return horas, err
	}
	defer filas.Close()

	for filas.Next() {
		var h int
		var t, tot int64
		if err := filas.Scan(&h, &t, &tot); err != nil {
			return horas, err
		}
		if h >= 0 && h < 24 {
			horas[h].Tickets, horas[h].Total = t, tot
		}
	}
	return horas, filas.Err()
}

// VentasPorCategoria agrupa por la categoría del producto
func (s *Store) VentasPorCategoria(desde, hasta string) ([]PorGrupo, error) {
	return s.agrupar(`CASE WHEN p.categoria = '' THEN 'Otros' ELSE p.categoria END`, desde, hasta)
}

// VentasPorCajero agrupa por el usuario que cobro
func (s *Store) VentasPorCajero(desde, hasta string) ([]PorGrupo, error) {
	return s.agrupar(`(SELECT nombre FROM usuarios WHERE id = v.usuario_id)`, desde, hasta)
}

func (s *Store) agrupar(expr, desde, hasta string) ([]PorGrupo, error) {
	filas, err := s.conn.Query(`
		SELECT `+expr+` AS g,
		       COUNT(DISTINCT v.id),
		       SUM(d.cantidad),
		       SUM(d.subtotal_centavos),
		       SUM(d.subtotal_centavos - d.cantidad * p.costo_centavos)`+unir+enPeriodo+`
		GROUP BY g ORDER BY SUM(d.subtotal_centavos) DESC`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var out []PorGrupo
	for filas.Next() {
		var x PorGrupo
		if err := filas.Scan(&x.Nombre, &x.Tickets, &x.Piezas, &x.Total, &x.Ganancia); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, filas.Err()
}

// Dormidos regresa productos activos con stock que no se vendieron en el periodo
func (s *Store) Dormidos(desde, hasta string) ([]Dormido, error) {
	filas, err := s.conn.Query(`
		SELECT p.nombre, CASE WHEN p.categoria = '' THEN 'Otros' ELSE p.categoria END,
		       p.stock, p.stock * p.costo_centavos AS valor
		FROM productos p
		WHERE p.activo = 1 AND p.stock > 0
		  AND p.id NOT IN (
		      SELECT d.producto_id FROM detalle_venta d
		      JOIN ventas v ON v.id = d.venta_id`+enPeriodo+`)
		ORDER BY valor DESC, p.nombre
		LIMIT 50`, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var out []Dormido
	for filas.Next() {
		var x Dormido
		if err := filas.Scan(&x.Nombre, &x.Categoria, &x.Stock, &x.Valor); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, filas.Err()
}
