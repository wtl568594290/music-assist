package main

import (
	"embed"
	"musicassist/internal/appmeta"
	"musicassist/internal/services"
	"musicassist/internal/win"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	appmeta.LoadEnv()
	notifier := notifications.New()
	app := application.New(application.Options{
		Name: win.ProductName(),
		Services: []application.Service{
			application.NewService(notifier),
			application.NewService(services.NewSyncService()),
			application.NewService(services.NewDocumentService()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	app.RegisterService(application.NewService(services.NewAppService(app, notifier)))
	app.RegisterService(application.NewService(services.NewSourceService(app)))
	app.RegisterService(application.NewService(services.NewUpdateService(app)))
	app.RegisterService(application.NewService(services.NewMetronomeService(app)))

	err := app.Run()

	if err != nil {
		log.Fatal(err)
	}
}
