package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	var service *App
	app := application.New(application.Options{
		Name:             "Markdown Viewer",
		Description:      "A focused Markdown file reader",
		FileAssociations: []string{".md", ".markdown"},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "markdown-viewer-zc310-tech",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if service == nil {
					return
				}
				for _, arg := range data.Args {
					if isMarkdownPath(arg) {
						service.emitOpenPath(arg)
					}
				}
			},
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "main",
		Title:                      "Markdown Viewer",
		URL:                        "/",
		Width:                      1180,
		Height:                     820,
		MinWidth:                   760,
		MinHeight:                  520,
		BackgroundColour:           application.NewRGBA(246, 244, 239, 255),
		DefaultContextMenuDisabled: false,
		EnableFileDrop:             true,
	})
	service = NewApp()
	service.app = app
	service.window = window
	app.RegisterService(application.NewService(service))
	app.OnShutdown(service.stopWatcher)

	app.Event.OnApplicationEvent(events.Common.ApplicationOpenedWithFile, func(event *application.ApplicationEvent) {
		for _, path := range event.Context().OpenedFiles() {
			if isInitialPath(path) {
				continue
			}
			service.emitOpenPath(path)
		}
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		for _, path := range event.Context().DroppedFiles() {
			service.emitOpenPath(path)
		}
	})
	window.Show()

	if err := app.Run(); err != nil {
		_, _ = os.Stderr.WriteString("Error: " + err.Error() + "\n")
	}
}
