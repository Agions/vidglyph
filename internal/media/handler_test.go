package media

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalMediaMiddlewareRangeServing(t *testing.T) {
	tmp := t.TempDir()
	videoPath := filepath.Join(tmp, "sample.mp4")
	payload := []byte("0123456789abcdef")
	if err := os.WriteFile(videoPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	handler := LocalMediaMiddleware(next)

	// 1. Non-media path passes through to next
	reqPass := httptest.NewRequest(http.MethodGet, "/index.html", nil)
	recPass := httptest.NewRecorder()
	handler.ServeHTTP(recPass, reqPass)
	if recPass.Code != http.StatusTeapot {
		t.Fatalf("expected passthrough 418, got %d", recPass.Code)
	}

	// 2. Disallowed extension is rejected
	reqBadExt := httptest.NewRequest(http.MethodGet, "/local-media?path="+url.QueryEscape("/etc/passwd"), nil)
	recBadExt := httptest.NewRecorder()
	handler.ServeHTTP(recBadExt, reqBadExt)
	if recBadExt.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed ext, got %d", recBadExt.Code)
	}

	// 3. Valid media file supports HTTP Range requests (206 Partial Content)
	reqRange := httptest.NewRequest(http.MethodGet, "/local-media?path="+url.QueryEscape(videoPath), nil)
	reqRange.Header.Set("Range", "bytes=4-7")
	recRange := httptest.NewRecorder()
	handler.ServeHTTP(recRange, reqRange)
	if recRange.Code != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content, got %d", recRange.Code)
	}
	if recRange.Body.String() != "4567" {
		t.Fatalf("expected range body '4567', got %q", recRange.Body.String())
	}
	if cors := recRange.Header().Get("Access-Control-Allow-Origin"); cors != "" {
		t.Fatalf("expected no wildcard CORS header, got %q", cors)
	}
}
