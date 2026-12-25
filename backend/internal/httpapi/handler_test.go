package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

type errorResponse struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Position *int   `json:"position"`
	} `json:"error"`
}

func intPtr(n int) *int { return &n }

func newTestHandler() http.Handler {
	return NewHandler(Config{})
}

func post(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCalculateSuccess(t *testing.T) {
	tests := []struct {
		body string
		want string
	}{
		{`{"expression":"2+3*4"}`, "14"},
		{`{"expression":"2+3*4","rounding":"half-even","decimalPlaces":2}`, "14.00"},
		{`{"expression":"2.5","decimalPlaces":0}`, "2"},
		{`{"expression":"2.5","rounding":"half-up","decimalPlaces":0}`, "3"},
		{`{"expression":"0.1+0.2"}`, "0.3"},
		{`{"expression":"1/3"}`, "0.3333333333333333333333333333333333"},
		{`{"expression":"2^0.5"}`, "1.4142135623731"},
		{`{"expression":"1/3","decimalPlaces":20}`, "0.33333333333333333333"},
		{`{"expression":"1","decimalPlaces":0}`, "1"},
		{`{"expression":"1/3","rounding":null,"decimalPlaces":null}`, "0.3333333333333333333333333333333333"},
		{"  \n{\"expression\": \"50 % 200\"}\n  ", "100"},
	}
	h := newTestHandler()
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			rec := post(t, h, tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if len(got) != 1 || got["result"] != tt.want {
				t.Errorf("body = %v, want {result: %q}", got, tt.want)
			}
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		status   int
		code     string
		position *int
	}{
		{"empty body", ``, 400, CodeMalformedRequest, nil},
		{"whitespace body", "  \n ", 400, CodeMalformedRequest, nil},
		{"invalid JSON", `{"expression":`, 400, CodeMalformedRequest, nil},
		{"not an object", `["2+2"]`, 400, CodeMalformedRequest, nil},
		{"string body", `"2+2"`, 400, CodeMalformedRequest, nil},
		{"null body", `null`, 400, CodeMalformedRequest, nil},
		{"trailing data", `{"expression":"1"} {}`, 400, CodeMalformedRequest, nil},
		{"trailing garbage", `{"expression":"1"} x`, 400, CodeMalformedRequest, nil},
		{"unknown field", `{"expression":"1","precision":3}`, 400, CodeMalformedRequest, nil},
		{"field with different case", `{"Expression":"1"}`, 400, CodeMalformedRequest, nil},
		{"missing expression", `{"rounding":"half-up"}`, 400, CodeMalformedRequest, nil},
		{"null expression", `{"expression":null}`, 400, CodeMalformedRequest, nil},
		{"number expression", `{"expression":42}`, 400, CodeMalformedRequest, nil},
		{"unknown rounding", `{"expression":"1","rounding":"up"}`, 400, CodeInvalidRounding, nil},
		{"rounding wrong case", `{"expression":"1","rounding":"HALF-UP"}`, 400, CodeInvalidRounding, nil},
		{"rounding not a string", `{"expression":"1","rounding":1}`, 400, CodeInvalidRounding, nil},
		{"negative places", `{"expression":"1","decimalPlaces":-1}`, 400, CodeInvalidDecimalPlaces, nil},
		{"too many places", `{"expression":"1","decimalPlaces":21}`, 400, CodeInvalidDecimalPlaces, nil},
		{"fractional places", `{"expression":"1","decimalPlaces":2.5}`, 400, CodeInvalidDecimalPlaces, nil},
		{"places with exponent", `{"expression":"1","decimalPlaces":1e1}`, 400, CodeInvalidDecimalPlaces, nil},
		{"places as string", `{"expression":"1","decimalPlaces":"2"}`, 400, CodeInvalidDecimalPlaces, nil},
		{"huge places", `{"expression":"1","decimalPlaces":99999999999999999999}`, 400, CodeInvalidDecimalPlaces, nil},
		{"empty expression", `{"expression":""}`, 400, CodeSyntaxError, intPtr(0)},
		{"syntax error", `{"expression":"2+*3"}`, 400, CodeSyntaxError, intPtr(2)},
		{"syntax before math", `{"expression":"1/0+"}`, 400, CodeSyntaxError, intPtr(4)},
		{"unknown name", `{"expression":"2+x"}`, 400, CodeSyntaxError, intPtr(2)},
		{"expression too long", `{"expression":"` + strings.Repeat("1", 1001) + `"}`, 400, CodeLimitExceeded, nil},
		{"number too long", `{"expression":"` + strings.Repeat("1", 101) + `"}`, 400, CodeLimitExceeded, intPtr(0)},
		{"nested too deep", `{"expression":"` + strings.Repeat("(", 65) + "1" + strings.Repeat(")", 65) + `"}`, 400, CodeLimitExceeded, intPtr(64)},
		{"division by zero", `{"expression":"1/0"}`, 422, CodeDivisionByZero, intPtr(1)},
		{"zero to the zero", `{"expression":"0^0"}`, 422, CodeUndefined, intPtr(1)},
		{"negative square root", `{"expression":"sqrt(-4)"}`, 422, CodeUndefined, intPtr(0)},
		{"exponent too large", `{"expression":"2^100000"}`, 422, CodeOutOfRange, intPtr(1)},
		{"body too large", `{"expression":"` + strings.Repeat("1", int(DefaultMaxBodyBytes)) + `"}`, 413, CodePayloadTooLarge, nil},
	}
	h := newTestHandler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := post(t, h, tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.status, rec.Body)
			}
			var got errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON %q: %v", rec.Body, err)
			}
			if got.Error.Code != tt.code {
				t.Errorf("code = %q, want %q", got.Error.Code, tt.code)
			}
			if got.Error.Message == "" {
				t.Error("message is empty")
			}
			switch {
			case tt.position == nil && got.Error.Position != nil:
				t.Errorf("position = %d, want none", *got.Error.Position)
			case tt.position != nil && (got.Error.Position == nil || *got.Error.Position != *tt.position):
				t.Errorf("position = %v, want %d", got.Error.Position, *tt.position)
			}
		})
	}
}

func TestUnknownFieldsAreNamed(t *testing.T) {
	rec := post(t, newTestHandler(), `{"expression":"1","b":1,"a":2}`)
	var got errorResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if want := `unknown field "a", "b"`; got.Error.Message != want {
		t.Errorf("message = %q, want %q", got.Error.Message, want)
	}
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		method string
		path   string
		status int
		code   string
		allow  string
	}{
		{http.MethodGet, "/healthz", 200, "", ""},
		{http.MethodHead, "/healthz", 200, "", ""},
		{http.MethodPost, "/healthz", 405, CodeMethodNotAllowed, "GET, HEAD"},
		{http.MethodGet, "/api/v1/calculate", 405, CodeMethodNotAllowed, "POST"},
		{http.MethodPut, "/api/v1/calculate", 405, CodeMethodNotAllowed, "POST"},
		{http.MethodGet, "/api/v1/other", 404, CodeNotFound, ""},
		{http.MethodPost, "/api/v2/calculate", 404, CodeNotFound, ""},
		{http.MethodGet, "/", 404, CodeNotFound, ""},
	}
	h := newTestHandler()
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
			if tt.method == http.MethodHead {
				return
			}
			if tt.code == "" {
				if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ok"}` {
					t.Errorf("body = %s", body)
				}
				return
			}
			var got errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Error.Code != tt.code {
				t.Errorf("body = %s, want code %s", rec.Body, tt.code)
			}
		})
	}
}

func TestRequestLog(t *testing.T) {
	var buf bytes.Buffer
	h := NewHandler(Config{Logger: slog.New(slog.NewJSONHandler(&buf, nil))})
	rec := post(t, h, `{"expression":"1/0"}`)
	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("missing X-Request-ID")
	}
	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log is not JSON: %q", buf.String())
	}
	want := map[string]any{
		"msg":        "request",
		"level":      "INFO",
		"method":     "POST",
		"path":       "/api/v1/calculate",
		"status":     float64(422),
		"error_code": CodeDivisionByZero,
		"request_id": rec.Header().Get("X-Request-ID"),
	}
	for k, v := range want {
		if entry[k] != v {
			t.Errorf("log[%q] = %v, want %v", k, entry[k], v)
		}
	}
	for _, k := range []string{"duration_ms", "bytes", "remote_addr"} {
		if _, ok := entry[k]; !ok {
			t.Errorf("log is missing %q", k)
		}
	}
	if strings.Contains(buf.String(), "1/0") {
		t.Error("log must not contain the expression")
	}
}

func TestRecovery(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := withRequestLog(logger, withRecovery(logger, panicking))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	var got errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Error.Code != CodeInternal {
		t.Errorf("body = %s", rec.Body)
	}
	if !strings.Contains(buf.String(), "boom") || !strings.Contains(buf.String(), `"level":"ERROR"`) {
		t.Errorf("log = %s", buf.String())
	}
}

func TestRecoveryAfterHeadersWritten(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	h := withRequestLog(logger, withRecovery(logger, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		panic("late")
	})))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusAccepted || rec.Body.Len() != 0 {
		t.Errorf("status = %d, body = %q", rec.Code, rec.Body)
	}
}

func TestRecoveryRepanicsOnAbort(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	h := withRecovery(logger, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", v)
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestToAPIErrorUnknown(t *testing.T) {
	got := toAPIError(nil)
	if got.status != http.StatusInternalServerError || got.code != CodeInternal {
		t.Errorf("toAPIError(nil) = %+v", got)
	}
	if got.Error() != "INTERNAL_ERROR: internal server error" {
		t.Errorf("Error() = %q", got.Error())
	}
}

func TestSecurityHeaders(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "index.html"), "<!doctype html>")
	h := NewHandler(Config{StaticDir: root})
	want := map[string]string{
		"Content-Security-Policy":    "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
		"Cross-Origin-Opener-Policy": "same-origin",
		"Referrer-Policy":            "no-referrer",
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
	}
	tests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/", ""},
		{http.MethodGet, "/client/route", ""},
		{http.MethodGet, "/missing.js", ""},
		{http.MethodGet, "/healthz", ""},
		{http.MethodPost, "/api/v1/calculate", `{"expression":"1+1"}`},
		{http.MethodPost, "/api/v1/calculate", `{"expression":"1/0"}`},
		{http.MethodPost, "/", ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			for name, value := range want {
				if got := rec.Header().Get(name); got != value {
					t.Errorf("%s = %q, want %q", name, got, value)
				}
			}
		})
	}
}
