//go:build !darwin

package capture

import (
	"fmt"
	"unsafe"
)

// CaptureWindowPNG is only implemented on darwin for verification snapshots.
func CaptureWindowPNG(_ unsafe.Pointer, _ string) error {
	return fmt.Errorf("window snapshot capture not implemented on this platform")
}

// SetAppIcon is a no-op on non-darwin platforms (handled by OS resources/Wails).
func SetAppIcon(_ []byte) {}
