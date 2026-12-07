package demo

import (
	"errors"
	"fmt"
	"log"

	"contrex/internal/db"
	"contrex/internal/models"
)

func main() {
	store, err := db.Abrir("pos.db")
	if err != nil {
		log.Fatal(err) // muestra el error y termina el programa
	}
	defer store.Cerrar()

	productosEjemplo(store)

	// Simular que el lector de código de barras leyó un producto.
	fmt.Println("== Escaneo de código de barras ==")
	p, err := store.ProductoPorCodigo("7501055300075")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s  %s  (quedan %d)\n\n", p.Nombre, models.FormatoPesos(p.PrecioCentavos), p.Stock)

	// Buscar por nombre, como en el buscador de la caja.
	fmt.Println("== Búsqueda: \"sab\" ==")
	resultados, err := store.BuscarProductos("sab")
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range resultados {
		fmt.Printf("%-25s %10s\n", r.Nombre, models.FormatoPesos(r.PrecioCentavos))
	}

	// Productos que hay que resurtir.
	fmt.Println("\n== Stock bajo ==")
	bajos, err := store.ProductosConStockBajo()
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range bajos {
		fmt.Printf("%-25s quedan %d (mínimo %d)\n", b.Nombre, b.Stock, b.StockMinimo)
	}
}

// Mete algunos productos la primera vez que se corre.
func productosEjemplo(store *db.Store) {
	ejemplos := []models.Producto{
		{CodigoBarras: "7501055300075", Nombre: "Coca-Cola 600ml", PrecioCentavos: 2200, CostoCentavos: 1500, Stock: 24, StockMinimo: 6},
		{CodigoBarras: "7501011115385", Nombre: "Sabritas Original 45g", PrecioCentavos: 2000, CostoCentavos: 1400, Stock: 4, StockMinimo: 10},
		{CodigoBarras: "7501011143524", Nombre: "Sabritas Limón 45g", PrecioCentavos: 2000, CostoCentavos: 1400, Stock: 15, StockMinimo: 10},
		{CodigoBarras: "7501000111206", Nombre: "Pan Blanco Grande", PrecioCentavos: 4850, CostoCentavos: 3800, Stock: 2, StockMinimo: 5},
		{CodigoBarras: "7501020515343", Nombre: "Leche Entera 1L", PrecioCentavos: 2890, CostoCentavos: 2300, Stock: 12, StockMinimo: 8},
	}

	for i := range ejemplos {
		if _, err := store.ProductoPorCodigo(ejemplos[i].CodigoBarras); err == nil {
			continue
		} else if !errors.Is(err, db.ErrProductoNoEncontrado) {
			log.Fatal(err)
		}
		if err := store.CrearProducto(&ejemplos[i]); err != nil {
			log.Fatal(err)
		}
	}
}
