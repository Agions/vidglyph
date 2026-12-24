package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"vidglyph/internal/capture"
	"vidglyph/internal/media"
	"vidglyph/internal/service"
)

//go:embed all:dist
var distAssets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func buildApplicationMenu(app *application.App) *application.Menu {
	menu := app.NewMenu()

	if runtime.GOOS == "darwin" {
		appMenu := menu.AddSubmenu("VidGlyph")
		appMenu.Add("关于 VidGlyph · 字映").OnClick(func(_ *application.Context) {
			app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "about"})
		})
		appMenu.AddSeparator()
		appMenu.Add("偏好设置...").SetAccelerator("CmdOrCtrl+,").OnClick(func(_ *application.Context) {
			app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "settings"})
		})
		appMenu.AddSeparator()
		appMenu.AddRole(application.ServicesMenu)
		appMenu.AddSeparator()
		appMenu.AddRole(application.Hide)
		appMenu.AddRole(application.HideOthers)
		appMenu.AddRole(application.UnHide)
		appMenu.AddSeparator()
		appMenu.AddRole(application.Quit)
	}

	fileMenu := menu.AddSubmenu("文件")
	fileMenu.Add("导入视频...").SetAccelerator("CmdOrCtrl+O").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "import"})
	})
	fileMenu.Add("保存工程").SetAccelerator("CmdOrCtrl+S").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "save-project"})
	})
	fileMenu.AddSeparator()
	fileMenu.Add("开始 / 停止提取").SetAccelerator("CmdOrCtrl+E").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "toggle-extract"})
	})
	fileMenu.Add("导出字幕...").SetAccelerator("CmdOrCtrl+Shift+E").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "export"})
	})
	if runtime.GOOS != "darwin" {
		fileMenu.AddSeparator()
		fileMenu.Add("偏好设置...").SetAccelerator("CmdOrCtrl+,").OnClick(func(_ *application.Context) {
			app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "settings"})
		})
		fileMenu.AddSeparator()
		fileMenu.AddRole(application.Quit)
	}

	editMenu := menu.AddSubmenu("编辑")
	editMenu.AddRole(application.Undo)
	editMenu.AddRole(application.Redo)
	editMenu.AddSeparator()
	editMenu.AddRole(application.Cut)
	editMenu.AddRole(application.Copy)
	editMenu.AddRole(application.Paste)
	editMenu.AddRole(application.SelectAll)

	viewMenu := menu.AddSubmenu("视图")
	viewMenu.Add("工作台").SetAccelerator("CmdOrCtrl+1").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "nav-workspace"})
	})
	viewMenu.Add("批量处理").SetAccelerator("CmdOrCtrl+2").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "nav-batch"})
	})
	viewMenu.Add("工程").SetAccelerator("CmdOrCtrl+3").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "nav-projects"})
	})
	viewMenu.Add("设置").SetAccelerator("CmdOrCtrl+4").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "nav-settings"})
	})
	viewMenu.AddSeparator()
	viewMenu.Add("快捷键速查").SetAccelerator("CmdOrCtrl+/").OnClick(func(_ *application.Context) {
		app.Event.Emit("vidglyph://menu-action", map[string]any{"action": "shortcuts"})
	})

	windowMenu := menu.AddSubmenu("窗口")
	windowMenu.AddRole(application.Minimise)
	windowMenu.AddRole(application.Zoom)
	if runtime.GOOS == "darwin" {
		windowMenu.AddSeparator()
		windowMenu.AddRole(application.Front)
	}

	return menu
}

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

	devTools := os.Getenv("VIDGLYPH_DEVTOOLS") == "1"

	app := application.New(application.Options{
		Name:        "VidGlyph",
		Description: "VidGlyph · 字映 — 本地优先的视频硬字幕提取与精编工坊",
		Icon:        appIcon,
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
	app.Menu.Set(buildApplicationMenu(app))

	capture.SetAppIcon(appIcon)

	winState := service.LoadWindowState()
	winOpts := application.WebviewWindowOptions{
		Title:                      "VidGlyph · 字映",
		Width:                      winState.Width,
		Height:                     winState.Height,
		MinWidth:                   760,
		MinHeight:                  600,
		EnableFileDrop:             true,
		URL:                        "/",
		BackgroundColour:           application.NewRGBA(11, 14, 21, 255),
		DevToolsEnabled:            devTools,
		DefaultContextMenuDisabled: !devTools,
		Mac: application.MacWindow{
			Appearance:              application.NSAppearanceNameDarkAqua,
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 40,
		},
	}
	if winState.HasPos {
		winOpts.InitialPosition = application.WindowXY
		winOpts.X = winState.X
		winOpts.Y = winState.Y
	}
	win := app.Window.NewWithOptions(winOpts)

	// 原生文件拖放：向前端派发绝对路径列表
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		if len(files) > 0 {
			app.Event.Emit("vidglyph://files-dropped", map[string]any{
				"files": files,
			})
		}
	})

	// 关闭保护与窗口几何状态持久化
	allowClose := false
	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !allowClose && pipelineSvc.HasActiveTasks() {
			event.Cancel()
			dlg := app.Dialog.Question().
				SetTitle("正在提取字幕").
				SetMessage("当前仍有后台字幕提取任务在运行。关闭窗口将立即取消这些任务，确定要关闭吗？")
			keepBtn := dlg.AddButton("继续提取")
			closeBtn := dlg.AddButton("取消任务并关闭")
			dlg.SetDefaultButton(keepBtn)
			dlg.SetCancelButton(keepBtn)
			closeBtn.OnClick(func() {
				pipelineSvc.CancelAll()
				allowClose = true
				win.Close()
			})
			dlg.Show()
			return
		}
		w, h := win.Size()
		x, y := win.Position()
		_ = service.SaveWindowState(service.WindowState{
			Width:  w,
			Height: h,
			X:      x,
			Y:      y,
			HasPos: true,
		})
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
