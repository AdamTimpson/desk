package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "desk",
		Description: "A small UI with a collection of tools, easy to access and all in one place",
		Services: []application.Service{
			application.NewService(&WeatherService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Desk",
		Width:  1200,
		Height: 800,
		// Mac: application.MacWindow{
		// 	InvisibleTitleBarHeight: 50,
		// 	Backdrop:                application.MacBackdropTranslucent,
		// 	TitleBar:                application.MacTitleBarHiddenInset,
		// },
		BackgroundColour: application.NewRGB(27, 27, 27),
		URL:              "/",
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
