package main

import (
	"embed"
	"log"

	"contrex/internal/db"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Base de datos en una ubicación fija
	ruta, err := db.Ruta()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Base de datos:", ruta)

	store, err := db.Abrir(ruta)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Cerrar()

	// Servicios que puede usar React.
	ses := NuevaSesion(store)
	caja := NuevaCaja(store, ses)
	inv := &Inventario{store: store, ses: ses}
	gen := &General{store: store, ses: ses}
	vts := &Ventas{store: store, ses: ses}
	prv := &Proveedores{store: store, ses: ses}
	rep := &Reportes{store: store, ses: ses}
	aj := &Ajustes{store: store, ses: ses}

	app := application.New(application.Options{
		Name:        "contrex",
		Description: "Punto de venta de escritorio",
		Services: []application.Service{
			application.NewService(ses),
			application.NewService(caja),
			application.NewService(inv),
			application.NewService(gen),
			application.NewService(vts),
			application.NewService(prv),
			application.NewService(rep),
			application.NewService(aj),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Contrex",
		Width:  1100,
		Height: 700,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(15, 17, 21),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
