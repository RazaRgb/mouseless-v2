package main

import (
	"changeme/src/services"
	"embed"
	"fmt"
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed frontend/dist
var assets embed.FS

func init() {

}

func main() {
	{ // slog setup
		file, err := os.OpenFile("./app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Printf("errored while opening log file %+v\n", err)
			return
		}

		Applogger := slog.New(slog.NewTextHandler(file, nil))
		slog.SetDefault(Applogger)

	}

	bounds := services.NewBoundsService()


	app := application.New(application.Options{
		Name:        "mouseless",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(bounds),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(event *application.ApplicationEvent) {
		window := app.Window.NewWithOptions(application.WebviewWindowOptions{
	//		StartState: application.WindowStateMinimised,
			AlwaysOnTop: true,
			IgnoreMouseEvents: true,
			Frameless: true,
			Title: "Window 1",

			Width:  app.Screen.GetPrimary().WorkArea.Width,
			Height: app.Screen.GetPrimary().WorkArea.Height,

			Mac: application.MacWindow{
				InvisibleTitleBarHeight: 50,
				Backdrop:                application.MacBackdropTranslucent,
				TitleBar:                application.MacTitleBarHiddenInset,
			},
			Windows: application.WindowsWindow{
				DisableFramelessWindowDecorations: true,
				HiddenOnTaskbar: true,
			},

			BackgroundColour: application.NewRGB(6, 7, 15),
			BackgroundType: application.BackgroundTypeTransparent,
			URL:              "/",

		})
		window.Hide()
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(event *application.ApplicationEvent) {
		bounds.Reset()
	})

	err := app.Run()

	if err != nil {
		slog.Error("Errored", "Err", err)
		return
	}
}

