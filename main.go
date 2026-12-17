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

const appTitle = "Misty Camp - A Band Camp Download Tool"

func init() {
	// Register the event payload types. The binding generator uses these
	// registrations to give the frontend a typed Events API. The names must be
	// string constants so the generator can discover them.
	application.RegisterEvent[string]("download")
	application.RegisterEvent[string]("errors")
}

func main() {
	version := appVersion()
	prefService := services.NewPreferenceService()
	downloadService := services.NewDownloadService()
	updateService := services.NewUpdateService(version)

	app := application.New(application.Options{
		Name:        "Misty Camp",
		Description: appTitle,
		Services: []application.Service{
			application.NewService(prefService),
			application.NewService(downloadService),
			application.NewService(updateService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Configure the GitHub Releases updater. On unsupported platforms (for
	// example Linux builds that are not AppImages) the app still starts and
	// the update check reports the reason.
	if err := services.InitUpdater(app, version); err != nil {
		log.Printf("自动更新初始化失败：%v", err)
	}

	// Restore the last normal window geometry when one is available. The
	// restored position is checked against the current displays once the
	// Wails runtime is ready.
	stateStore := newWindowStateStore()
	savedState, hasSavedState := stateStore.load()

	initialWidth, initialHeight := initialWindowSize(defaultWindowWidth, defaultWindowHeight)
	windowOptions := application.WebviewWindowOptions{
		Name:             "main",
		Title:            appTitle,
		Width:            initialWidth,
		Height:           initialHeight,
		MinWidth:         minWindowWidth,
		MinHeight:        minWindowHeight,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(14, 15, 18),
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 52,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	}
	if hasSavedState {
		windowOptions.Width, windowOptions.Height = initialWindowSize(
			max(savedState.Width, minWindowWidth),
			max(savedState.Height, minWindowHeight),
		)
		windowOptions.InitialPosition = application.WindowXY
		windowOptions.X = savedState.X
		windowOptions.Y = savedState.Y
	}

	window := app.Window.NewWithOptions(windowOptions)

	keeper := newWindowStateKeeper(window, stateStore, savedState)
	keeper.watch(app)
	app.OnShutdown(keeper.flush)
	restoreWindowMode(app, window, savedState)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
