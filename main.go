package main

import (
	"changeme/src/services"
	"embed"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed frontend/dist
var assets embed.FS

func main() {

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
		return
	}
}

