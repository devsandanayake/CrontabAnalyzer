// Package api exposes the analyzer over HTTP.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"crontab-analyzer/backend/internal/ai"
	"crontab-analyzer/backend/internal/crontab"
)

const (
	maxBodyBytes = 256 << 10 // 256 KiB
	maxLines     = 2000
	aiTimeout    = 3 * time.Minute
)

type Config struct {
	CORSOrigins []string
	TrustProxy  bool    // a reverse proxy you run appends the client IP to X-Forwarded-For
	AIPerMinute float64 // AI requests per minute per client IP
	AIBurst     int
	Version     string
}

type Server struct {
	cfg       Config
	explainer *ai.Explainer // nil when AI is off
	log       *slog.Logger

	mu       sync.Mutex
	limiters map[string]*limiterEntry
}

type limiterEntry struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

func New(cfg Config, explainer *ai.Explainer, log *slog.Logger) *Server {
	if cfg.AIPerMinute <= 0 {
		cfg.AIPerMinute = 6
	}
	if cfg.AIBurst <= 0 {
		cfg.AIBurst = 3
	}
	return &Server{cfg: cfg, explainer: explainer, log: log, limiters: map[string]*limiterEntry{}}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/config", s.handleConfig)
	mux.HandleFunc("POST /api/v1/analyze", s.handleAnalyze)
	mux.HandleFunc("POST /api/v1/explain", s.handleExplain)
	return s.recoverer(s.logRequests(s.cors(mux)))
}

// AnalyzeRequest is the body of /analyze and /explain.
type AnalyzeRequest struct {
	Crontab         string `json:"crontab"`
	Format          string `json:"format"`          // "user" (default) or "system"
	ServerTimezone  string `json:"serverTimezone"`  // IANA name, default UTC
	DisplayTimezone string `json:"displayTimezone"` // IANA name, default = server
	WindowDays      int    `json:"windowDays"`
	NextRuns        int    `json:"nextRuns"`
}

type ExplainResponse struct {
	Explanation *ai.Explanation `json:"explanation"`
	Usage       *ai.Usage       `json:"usage"`
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleConfig(w http.ResponseWriter, _ *http.Request) {
	cfg := map[string]any{
		"version":       s.cfg.Version,
		"aiEnabled":     s.explainer != nil,
		"maxLines":      maxLines,
		"maxWindowDays": crontab.MaxWindowDays,
	}
	if s.explainer != nil {
		cfg["aiModel"] = s.explainer.Model()
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	report, ok := s.decodeAndAnalyze(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleExplain(w http.ResponseWriter, r *http.Request) {
	if s.explainer == nil {
		writeError(w, http.StatusServiceUnavailable, "ai_disabled", "AI is not configured on this server. Set ANTHROPIC_API_KEY to turn it on.")
		return
	}
	if !s.allowAI(s.clientIP(r)) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many AI requests. Try again in a minute.")
		return
	}
	report, ok := s.decodeAndAnalyze(w, r)
	if !ok {
		return
	}
	if len(report.Jobs) == 0 {
		writeError(w, http.StatusBadRequest, "no_jobs", "The crontab has no jobs to explain.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), aiTimeout)
	defer cancel()
	explanation, usage, err := s.explainer.Explain(ctx, report)
	if usage != nil {
		s.log.Info("ai usage", "model", usage.Model, "input_tokens", usage.InputTokens, "output_tokens", usage.OutputTokens)
	}
	switch {
	case errors.Is(err, ai.ErrRefused):
		writeError(w, http.StatusUnprocessableEntity, "ai_refused", err.Error())
		return
	case err != nil:
		s.log.Error("ai explain failed", "err", err)
		writeError(w, http.StatusBadGateway, "ai_failed", "The AI request failed. Try again later.")
		return
	}
	writeJSON(w, http.StatusOK, ExplainResponse{Explanation: explanation, Usage: usage})
}

func (s *Server) decodeAndAnalyze(w http.ResponseWriter, r *http.Request) (*crontab.Report, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req AnalyzeRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large", "The crontab is larger than 256 KB.")
		} else {
			writeError(w, http.StatusBadRequest, "bad_json", "The request body is not valid JSON: "+err.Error())
		}
		return nil, false
	}
	if strings.TrimSpace(req.Crontab) == "" {
		writeError(w, http.StatusBadRequest, "empty", "Paste a crontab to analyze.")
		return nil, false
	}
	if n := strings.Count(req.Crontab, "\n") + 1; n > maxLines {
		writeError(w, http.StatusRequestEntityTooLarge, "too_many_lines", "The crontab has more than 2000 lines.")
		return nil, false
	}

	serverTZ, err := loadTZ(req.ServerTimezone, time.UTC)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_timezone", "Unknown server time zone: "+req.ServerTimezone)
		return nil, false
	}
	displayTZ, err := loadTZ(req.DisplayTimezone, serverTZ)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_timezone", "Unknown display time zone: "+req.DisplayTimezone)
		return nil, false
	}

	format := crontab.FormatUser
	switch req.Format {
	case "", "user":
	case "system":
		format = crontab.FormatSystem
	default:
		writeError(w, http.StatusBadRequest, "bad_format", `format must be "user" or "system"`)
		return nil, false
	}

	return crontab.Analyze(req.Crontab, crontab.Options{
		Format:     format,
		ServerTZ:   serverTZ,
		DisplayTZ:  displayTZ,
		WindowDays: req.WindowDays,
		NextRuns:   req.NextRuns,
	}), true
}

func loadTZ(name string, def *time.Location) (*time.Location, error) {
	if name == "" {
		return def, nil
	}
	if name == "Local" {
		return nil, errors.New("Local is not allowed")
	}
	return time.LoadLocation(name)
}

// allowAI applies a per-IP token bucket to the AI endpoint, which costs money.
func (s *Server) allowAI(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	// Drop idle limiters so the map does not grow forever.
	if len(s.limiters) > 10_000 {
		for k, e := range s.limiters {
			if now.Sub(e.lastSeen) > 10*time.Minute {
				delete(s.limiters, k)
			}
		}
	}
	e, ok := s.limiters[ip]
	if !ok {
		e = &limiterEntry{lim: rate.NewLimiter(rate.Limit(s.cfg.AIPerMinute/60), s.cfg.AIBurst)}
		s.limiters[ip] = e
	}
	e.lastSeen = now
	return e.lim.Allow()
}

// clientIP returns the address used for rate limiting. With TrustProxy it
// takes the LAST X-Forwarded-For entry: the one your own reverse proxy
// appended. Earlier entries come from the client and can be forged.
func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if fwd := r.Header.Values("X-Forwarded-For"); len(fwd) > 0 {
			parts := strings.Split(fwd[len(fwd)-1], ",")
			if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}
