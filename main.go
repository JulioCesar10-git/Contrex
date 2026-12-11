package main

import (
	"embed"
	"log"
	"time"

	"contrex/internal/db"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Mete los archivos compilados de React (frontend/dist) dentro del ejecutable.
//
//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Evento de ejemplo de la plantilla: manda la hora cada segundo.
	application.RegisterEvent[string]("time")
}

func main() {
	// ← nuevo: abrir la base de datos y preparar la caja
	ruta, err := db.Ruta()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Base de datos:", ruta)

	store, err := db.Abrir(ruta)

	caja, err := NuevaCaja(store)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:        "contrex",
		Description: "Punto de venta de escritorio", // ← cambiado
		Services: []application.Service{
			application.NewService(caja),
			application.NewService(&Inventario{store: store}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Contrex", // ← cambiado
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// ← cambiado: "=" en vez de ":=" porque err ya existe desde arriba
	err = app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
