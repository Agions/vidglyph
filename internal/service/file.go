package service

import (
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// FileService provides native file dialogs and filesystem operations.
type FileService struct {
	app *application.App
}

// NewFileService creates a FileService instance.
func NewFileService() *FileService {
	return &FileService{}
}

// SetApp attaches the Wails application instance for native dialogs.
func (f *FileService) SetApp(app *application.App) {
	f.app = app
}

// OpenVideoFileDialog opens a native OS file picker for video files.
func (f *FileService) OpenVideoFileDialog() (string, error) {
	if f.app == nil {
		return "", nil
	}
	dialog := f.app.Dialog.OpenFile().
		SetTitle("选择视频文件").
		AddFilter("Video Files", "*.mp4;*.mkv;*.avi;*.mov;*.webm;*.flv;*.m4v")
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", nil
	}
	return path, nil
}

// SaveSubtitlesFileDialog opens a native OS save dialog and writes subtitle content.
func (f *FileService) SaveSubtitlesFileDialog(defaultName string, content string) (string, error) {
	if f.app == nil {
		return "", nil
	}
	dialog := f.app.Dialog.SaveFile().
		SetFilename(defaultName)
	path, err := dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		return "", nil
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// WriteTextFile writes UTF-8 text to disk.
func (f *FileService) WriteTextFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

// ReadTextFile reads UTF-8 text from disk.
func (f *FileService) ReadTextFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
