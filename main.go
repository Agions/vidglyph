package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"vidglyph/internal/capture"
	"vidglyph/internal/media"
	"vidglyph/internal/service"
)

//go:embed all:dist
var distAssets embed.FS

func main() {
	closeLog := service.InitLogger()
	defer closeLog()

	subFS, err := fs.Sub(distAssets, "dist")
	if err != nil {
		log.Fatalf("failed to load embedded dist assets: %v", err)
	}

	systemSvc := service.NewSystemService()
	videoSvc := service.NewVideoService()
	fileSvc := service.NewFileService()
	keyringSvc := service.NewKeyringService()
	storageSvc := service.NewStorageService()
	pipelineSvc := service.NewPipelineService()

	app := application.New(application.Options{
		Name:        "VidGlyph",
		Description: "VidGlyph · 字映 — 本地优先的高性能视频硬字幕光学解析与多轨精编工坊 (Go + Wails v3)",
		Services: []application.Service{
			application.NewService(systemSvc),
			application.NewService(videoSvc),
			application.NewService(fileSvc),
			application.NewService(keyringSvc),
			application.NewService(storageSvc),
			application.NewService(pipelineSvc),
		},
		Assets: application.AssetOptions{
			Handler:    application.BundledAssetFileServer(subFS),
			Middleware: media.LocalMediaMiddleware,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	fileSvc.SetApp(app)
	pipelineSvc.SetApp(app)

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "VidGlyph · 字映 — 视频字幕光学解析工坊",
		Width:           1400,
		Height:          900,
		MinWidth:        760,
		MinHeight:       600,
		URL:             "/",
		DevToolsEnabled: os.Getenv("VIDGLYPH_DEVTOOLS") == "1",
	})

	if capturePath := os.Getenv("VIDGLYPH_CAPTURE_PATH"); capturePath != "" {
		go func() {
			time.Sleep(3 * time.Second)
			if err := capture.CaptureWindowPNG(win.NativeWindow(), capturePath); err != nil {
				log.Printf("window snapshot failed: %v", err)
			} else {
				log.Printf("window snapshot saved to %s", capturePath)
			}
			app.Quit()
		}()
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
