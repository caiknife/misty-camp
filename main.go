package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/caiknife/misty-camp/backend/services"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

const appTitle = "Misty Camp - A BandCamp Download Tool"

func init() {
	// Register the event payload types. The binding generator uses these
	// registrations to give the frontend a typed Events API. The names must be
	// string constants so the generator can discover them.
	application.RegisterEvent[string]("download")
	application.RegisterEvent[string]("errors")
}

func main() {
	prefService := services.NewPreferenceService()
	downloadService := services.NewDownloadService()

	app := application.New(application.Options{
		Name:        "Misty Camp",
		Description: appTitle,
		Services: []application.Service{
			application.NewService(prefService),
			application.NewService(downloadService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            appTitle,
		Width:            1024,
		Height:           768,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
