package httpapi

import (
	"log/slog"
	"net/http"

	"fullstack-calculator/backend/internal/calculator"
)

const DefaultMaxBodyBytes int64 = 4 << 10

type Config struct {
	Calculator   *calculator.Calculator
	Logger       *slog.Logger
	StaticDir    string
	MaxBodyBytes int64
}

type calculateResponse struct {
	Result string `json:"result"`
}

type healthResponse struct {
	Status string `json:"status"`
}

func NewHandler(cfg Config) http.Handler {
	if cfg.Calculator == nil {
		cfg.Calculator = calculator.New(calculator.DefaultLimits)
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.DiscardHandler)
	}
	if cfg.MaxBodyBytes <= 0 {
		cfg.MaxBodyBytes = DefaultMaxBodyBytes
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/calculate", calculateHandler(cfg.Calculator, cfg.MaxBodyBytes))
	mux.HandleFunc("/api/v1/calculate", methodNotAllowed(http.MethodPost))
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("/healthz", methodNotAllowed("GET, HEAD"))
	mux.HandleFunc("/api/", notFound)
	if cfg.StaticDir != "" {
		mux.Handle("/", newStaticHandler(cfg.StaticDir))
	} else {
		mux.HandleFunc("/", notFound)
	}
	return withRequestLog(cfg.Logger, withSecurityHeaders(withRecovery(cfg.Logger, mux)))
}

func calculateHandler(calc *calculator.Calculator, maxBodyBytes int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := decodeCalculateRequest(w, r, maxBodyBytes)
		if err != nil {
			writeError(w, r, err)
			return
		}
		result, err := calc.Evaluate(req.Expression, req.Options)
		if err != nil {
			writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, calculateResponse{Result: result})
	}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}
