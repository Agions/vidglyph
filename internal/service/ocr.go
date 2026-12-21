package service

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
)

// OCREngine defines the pluggable backend OCR abstraction (e.g. Tesseract CLI, ONNX PP-OCRv4).
type OCREngine interface {
	Name() string
	Recognize(ctx context.Context, imgBytes []byte, lang string) (string, error)
}

// TesseractCLIEngine invokes the system tesseract binary over stdin/stdout pipes.
type TesseractCLIEngine struct{}

func (e *TesseractCLIEngine) Name() string {
	return "tesseract-cli"
}

func (e *TesseractCLIEngine) Recognize(ctx context.Context, imgBytes []byte, lang string) (string, error) {
	tessLang := mapTesseractLang(lang)
	tessPath, _ := resolveBinary("tesseract")
	cmd := exec.CommandContext(ctx, tessPath, "stdin", "stdout", "-l", tessLang, "--psm", "6")
	cmd.Stdin = bytes.NewReader(imgBytes)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
