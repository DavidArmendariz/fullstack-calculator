package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	staticDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		env     map[string]string
		want    config
		wantErr string
	}{
		{"defaults", nil, config{addr: ":8080"}, ""},
		{"port", map[string]string{"PORT": "9000"}, config{addr: ":9000"}, ""},
		{"static dir", map[string]string{"STATIC_DIR": staticDir}, config{addr: ":8080", staticDir: staticDir}, ""},
		{"port not a number", map[string]string{"PORT": "http"}, config{}, "PORT must be"},
		{"port out of range", map[string]string{"PORT": "70000"}, config{}, "PORT must be"},
		{"port zero", map[string]string{"PORT": "0"}, config{}, "PORT must be"},
		{"static dir without index", map[string]string{"STATIC_DIR": t.TempDir()}, config{}, "does not contain index.html"},
		{"static dir missing", map[string]string{"STATIC_DIR": filepath.Join(staticDir, "nope")}, config{}, "does not contain index.html"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loadConfig(func(k string) string { return tt.env[k] })
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("config = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestServerTimeouts(t *testing.T) {
	srv := newServer(config{addr: ":0"}, slog.New(slog.DiscardHandler))
	if srv.ReadHeaderTimeout == 0 || srv.ReadTimeout == 0 || srv.WriteTimeout == 0 || srv.IdleTimeout == 0 {
		t.Errorf("all server timeouts must be set: %+v", srv)
	}
}

func TestServeAndGracefulShutdown(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, newServer(config{addr: listener.Addr().String()}, logger), listener, logger)
	}()

	resp, err := http.Get("http://" + listener.Addr().String() + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "ok") {
		t.Fatalf("healthz = %d %s", resp.StatusCode, body)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not shut down")
	}
	for _, msg := range []string{"server started", "shutting down", "server stopped cleanly"} {
		if !strings.Contains(logs.String(), msg) {
			t.Errorf("logs are missing %q", msg)
		}
	}
}

func TestRunRejectsBadConfig(t *testing.T) {
	err := run(context.Background(), slog.New(slog.DiscardHandler), func(k string) string {
		if k == "PORT" {
			return "bad"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestServeReturnsListenerErrors(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	logger := slog.New(slog.DiscardHandler)
	err = serve(context.Background(), newServer(config{}, logger), listener, logger)
	if err == nil {
		t.Fatal("expected an error from a closed listener")
	}
}
