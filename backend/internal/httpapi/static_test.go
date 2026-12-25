package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const secretContent = "TOP-SECRET-CONTENT"

func TestStaticFiles(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "dist")
	writeFile(t, filepath.Join(root, "index.html"), "<!doctype html><title>app</title>")
	writeFile(t, filepath.Join(root, "assets", "app-123.js"), "console.log('app')")
	writeFile(t, filepath.Join(root, "favicon.svg"), "<svg></svg>")
	writeFile(t, filepath.Join(parent, "secret.txt"), secretContent)

	tests := []struct {
		method       string
		path         string
		status       int
		bodyContains string
		cache        string
	}{
		{http.MethodGet, "/", 200, "<title>app</title>", "no-cache"},
		{http.MethodGet, "/index.html", 301, "", "no-cache"},
		{http.MethodGet, "/assets/app-123.js", 200, "console.log", "public, max-age=31536000, immutable"},
		{http.MethodGet, "/favicon.svg", 200, "<svg>", "no-cache"},
		{http.MethodGet, "/settings", 200, "<title>app</title>", "no-cache"},
		{http.MethodGet, "/deep/client/route", 200, "<title>app</title>", "no-cache"},
		{http.MethodGet, "/missing.js", 404, "NOT_FOUND", "no-store"},
		{http.MethodGet, "/assets/", 404, "NOT_FOUND", "no-store"},
		{http.MethodGet, "/../secret.txt", 307, "", ""},
		{http.MethodGet, "/secret.txt", 404, "NOT_FOUND", "no-store"},
		{http.MethodGet, "/api/v1/missing", 404, "NOT_FOUND", "no-store"},
		{http.MethodHead, "/", 200, "", "no-cache"},
		{http.MethodPost, "/", 405, "METHOD_NOT_ALLOWED", "no-store"},
		{http.MethodGet, "/healthz", 200, `"ok"`, "no-store"},
	}
	h := NewHandler(Config{StaticDir: root})
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", nil)
			req.URL.Path = tt.path
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.status, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tt.bodyContains) {
				t.Errorf("body = %q, want it to contain %q", rec.Body, tt.bodyContains)
			}
			if strings.Contains(rec.Body.String(), secretContent) {
				t.Error("served a file outside the static directory")
			}
			if got := rec.Header().Get("Cache-Control"); got != tt.cache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.cache)
			}
		})
	}
}

func TestStaticHandlerRejectsTraversal(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "dist")
	writeFile(t, filepath.Join(root, "index.html"), "<!doctype html>")
	writeFile(t, filepath.Join(parent, "secret.txt"), secretContent)
	h := newStaticHandler(root)
	for _, p := range []string{"/../secret.txt", "/assets/../../secret.txt", "..%2fsecret.txt"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.URL.Path = p
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if strings.Contains(rec.Body.String(), secretContent) {
			t.Errorf("%s served a file outside the static directory", p)
		}
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", p, rec.Code)
		}
	}
}

func TestStaticHandlerHidesDotfiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "index.html"), "<!doctype html>")
	writeFile(t, filepath.Join(root, ".env"), secretContent)
	writeFile(t, filepath.Join(root, ".git", "config"), secretContent)
	writeFile(t, filepath.Join(root, "assets", ".secret.js"), secretContent)
	h := newStaticHandler(root)
	for _, p := range []string{"/.env", "/.git/config", "/.git", "/assets/.secret.js", "/assets/./.secret.js"} {
		t.Run(p, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.URL.Path = p
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if strings.Contains(rec.Body.String(), secretContent) {
				t.Error("served a dotfile")
			}
			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", rec.Code)
			}
		})
	}
}
