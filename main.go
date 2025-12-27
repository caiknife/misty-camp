package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"misty/backend/enums"
)

//go:embed all:frontend/dist
var assets embed.FS

const appName = "Misty"

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:      appName,
		Width:      1024,
		Height:     768,
		Fullscreen: false,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []any{
			app,
		},
		EnumBind: []any{
			enums.AllEvents,
		},
		Mac:     &mac.Options{},
		Windows: &windows.Options{},
		Linux:   &linux.Options{},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
