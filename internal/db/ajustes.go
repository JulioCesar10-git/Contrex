package db

// Ajustes regresa todos los ajustes guardados
func (s *Store) Ajustes() (map[string]string, error) {
	filas, err := s.conn.Query(`SELECT clave, valor FROM ajustes`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	m := map[string]string{}
	for filas.Next() {
		var k, v string
		if err := filas.Scan(&k, &v); err != nil {
			return nil, err
		}
		m[k] = v
	}
	return m, filas.Err()
}

// GuardarAjustes guarda o actualiza varios ajustes de un jalon
func (s *Store) GuardarAjustes(m map[string]string) error {
	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for k, v := range m {
		if _, err := tx.Exec(`
			INSERT INTO ajustes (clave, valor) VALUES (?, ?)
			ON CONFLICT (clave) DO UPDATE SET valor = excluded.valor`, k, v); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Respaldar copia toda la base a otro archivo  aunque la app esté abierta
// VACUUM INTO hace una copia limpia y consistente(no a medias)
func (s *Store) Respaldar(ruta string) error {
	_, err := s.conn.Exec(`VACUUM INTO ?`, ruta)
	return err
}
