package main

import (
	"errors"
	"fmt"
	"log"

	"contrex/internal/db"
	"contrex/internal/models"
	"contrex/internal/services"
)

func main() {
	store, err := db.Abrir("pos.db")
	if err != nil {
		log.Fatal(err) // muestra el error y termina el programa
	}
	defer store.Cerrar()

	cargarEjemplos(store)
	cajero := asegurarCajero(store)
	fmt.Printf("Cajero: %s\n\n", cajero.Nombre)

	// El cajero escanea productos
	var c services.Carrito
	escanear(store, &c, "7501055300075", 2)  // 2 Coca-Cola
	escanear(store, &c, "7501011143524", 1)  // 1 Sabritas Limón
	escanear(store, &c, "7501020515343", 1)  // 1 Leche
	escanear(store, &c, "7501000111206", 10) // 10 panes: no hay tantos
	escanear(store, &c, "0000000000000", 1)  // código que no existe

	// Mostrar lo que lleva
	fmt.Println("\n==== CARRITO ====")
	for _, it := range c.Items() {
		fmt.Printf("%2d x %-20s %9s\n", it.Cant, it.Prod.Nombre, models.FormatoPesos(it.Subtotal()))
	}
	fmt.Printf("%25s %9s\n", "Total", models.FormatoPesos(c.Total()))

	// Intentar cobrar con un billete que no pasa
	if _, err := services.Cobrar(store, &c, cajero.ID, models.PagoEfectivo, 5000); err != nil {
		fmt.Printf("\nPaga con $50.00 -> ✗ %v\n", err)
	}

	v, err := services.Cobrar(store, &c, cajero.ID, models.PagoEfectivo, 10000)
	if err != nil {
		log.Fatal(err)
	}
	imprimirTicket(store, v.ID)

	// El stock bajo
	fmt.Println("\n== Stock bajo ==")
	bajos, err := store.ProductosConStockBajo()
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range bajos {
		fmt.Printf("%-25s quedan %d (mínimo %d)\n", b.Nombre, b.Stock, b.StockMinimo)
	}

}

// Escanear un producto por codigo y lo agrega al carrito
func escanear(store *db.Store, c *services.Carrito, cod string, cant int64) {
	p, err := store.ProductoPorCodigo(cod)
	if err != nil {
		fmt.Printf("Escanea %s -> ✗ %v\n", cod, err)
		return
	}
	if err := c.Agregar(p, cant); err != nil {
		fmt.Printf("Escanea %d x %s -> ✗ %v (hay %d)\n", cant, p.Nombre, err, p.Stock)
		return
	}
	fmt.Printf("Escanea %d x %s -> ✓\n", cant, p.Nombre)
}

// Mostrar el ticket
func imprimirTicket(store *db.Store, id int64) {
	v, err := store.Venta(id)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n============ TICKET ============")
	fmt.Printf("Venta #%d   %s\n", v.ID, v.Fecha.Format("02/01/2006 15:04"))
	fmt.Println("--------------------------------")
	for _, d := range v.Detalles {
		fmt.Printf("%2d x %-8s %18s\n", d.Cantidad,
			models.FormatoPesos(d.PrecioUnitarioCentavos), models.FormatoPesos(d.SubtotalCentavos))
	}
	fmt.Println("--------------------------------")
	fmt.Printf("%-14s %17s\n", "TOTAL", models.FormatoPesos(v.TotalCentavos))
	fmt.Printf("%-14s %17s\n", "Pagó ("+string(v.MetodoPago)+")", models.FormatoPesos(v.PagadoCentavos))
	fmt.Printf("%-14s %17s\n", "Cambio", models.FormatoPesos(v.CambioCentavos))
	fmt.Println("================================")
}

func asegurarCajero(store *db.Store) models.Usuario {
	u, err := store.UsuarioPor("cajero1")
	if err == nil {
		return u
	}
	if !errors.Is(err, db.ErrNoUsuario) {
		log.Fatal(err)
	}

	u = models.Usuario{Nombre: "Cajero de prueba", Usuario: "cajero1", PasswordHash: "-", Rol: models.RolCajero}
	if err := store.CrearUsuario(&u); err != nil {
		log.Fatal(err)
	}
	return u
}

// Mete algunos productos la primera vez que se corre.
func cargarEjemplos(store *db.Store) {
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
