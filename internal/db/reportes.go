package db

// Resumen son los totales de un periodo
type Resumen struct {
	Ventas   int64 // centavos vendidos
	Ganancia int64 // centavos de ganancia
	Tickets  int64 // número de ventas
	Piezas   int64 // artículos vendidos
}

// Vendido es un renglón del top de productos
type Vendido struct {
	ID     int64
	Nombre string
	Piezas int64
	Total  int64 // centavos
}

// La base de las consultas
const unir = `
	FROM ventas v
	JOIN detalle_venta d ON d.venta_id = v.id
	JOIN productos p     ON p.id = d.producto_id`

// ResumenDia regresa los totales de un día ("AAAA-MM-DD")
func (s *Store) ResumenDia(dia string) (Resumen, error) {
	var r Resumen
	err := s.conn.QueryRow(`
		SELECT
			COALESCE(SUM(d.subtotal_centavos), 0),
			COALESCE(SUM(d.subtotal_centavos - d.cantidad * p.costo_centavos), 0),
			COUNT(DISTINCT v.id),
			COALESCE(SUM(d.cantidad), 0)`+unir+`
		WHERE v.cancelada = 0 AND substr(v.fecha, 1, 10) = ?`, dia).
		Scan(&r.Ventas, &r.Ganancia, &r.Tickets, &r.Piezas)
	return r, err
}

// GananciaPorMes regresa 12 números (enero a diciembre) con la ganancia de cada mes
func (s *Store) GananciaPorMes(anio string) ([]int64, error) {
	meses := make([]int64, 12)

	filas, err := s.conn.Query(`
		SELECT
			CAST(substr(v.fecha, 6, 2) AS INTEGER) AS mes,
			SUM(d.subtotal_centavos - d.cantidad * p.costo_centavos)`+unir+`
		WHERE v.cancelada = 0 AND substr(v.fecha, 1, 4) = ?
		GROUP BY mes`, anio)
	if err != nil {
		return meses, err
	}
	defer filas.Close()

	for filas.Next() {
		var mes, g int64
		if err := filas.Scan(&mes, &g); err != nil {
			return meses, err
		}
		if mes >= 1 && mes <= 12 {
			meses[mes-1] = g
		}
	}
	return meses, filas.Err()
}

// MasVendidos regresa los n productos con más piezas vendidas desde una fecha
func (s *Store) MasVendidos(desde string, n int) ([]Vendido, error) {
	filas, err := s.conn.Query(`
		SELECT p.id, p.nombre, SUM(d.cantidad) AS piezas, SUM(d.subtotal_centavos)`+unir+`
		WHERE v.cancelada = 0 AND substr(v.fecha, 1, 10) >= ?
		GROUP BY p.id
		ORDER BY piezas DESC, p.nombre
		LIMIT ?`, desde, n)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var vs []Vendido
	for filas.Next() {
		var v Vendido
		if err := filas.Scan(&v.ID, &v.Nombre, &v.Piezas, &v.Total); err != nil {
			return nil, err
		}
		vs = append(vs, v)
	}
	return vs, filas.Err()
}
