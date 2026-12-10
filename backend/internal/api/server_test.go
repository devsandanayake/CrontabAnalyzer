package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() *httptest.Server {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httptest.NewServer(New(Config{CORSOrigins: []string{"http://localhost:3000"}}, nil, log).Handler())
}

func post(t *testing.T, url, body string) (*http.Response, map[string]any) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func TestAnalyzeEndpoint(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	resp, out := post(t, srv.URL+"/api/v1/analyze",
		`{"crontab":"0 2 * * * /bin/backup\n0 2 * * * /bin/report","serverTimezone":"Asia/Colombo","displayTimezone":"UTC"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body %v", resp.StatusCode, out)
	}
	if jobs := out["jobs"].([]any); len(jobs) != 2 {
		t.Errorf("jobs = %d", len(jobs))
	}
	if overlaps := out["overlaps"].([]any); len(overlaps) != 1 {
		t.Errorf("overlaps = %d", len(overlaps))
	}
}

func TestAnalyzeValidation(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	cases := map[string]int{
		`{"crontab":""}`: http.StatusBadRequest,
		`{"crontab":"* * * * * x","serverTimezone":"Mars/Base"}`: http.StatusBadRequest,
		`{"crontab":"* * * * * x","format":"weird"}`:             http.StatusBadRequest,
		`{"crontab":"* * * * * x","unknown":1}`:                  http.StatusBadRequest,
		`not json`:                                               http.StatusBadRequest,
		`{"crontab":"` + strings.Repeat("x", 300<<10) + `"}`:     http.StatusRequestEntityTooLarge,
	}
	for body, want := range cases {
		resp, _ := post(t, srv.URL+"/api/v1/analyze", body)
		if resp.StatusCode != want {
			t.Errorf("body %.40q: status = %d, want %d", body, resp.StatusCode, want)
		}
	}
}

func TestExplainDisabled(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	resp, _ := post(t, srv.URL+"/api/v1/explain", `{"crontab":"* * * * * x"}`)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", resp.StatusCode)
	}
}

func TestCORS(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/api/v1/analyze", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("allow-origin = %q", got)
	}

	req.Header.Set("Origin", "http://evil.example")
	resp, _ = http.DefaultClient.Do(req)
	resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unexpected allow-origin %q for unknown origin", got)
	}
}

func TestClientIP(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:5555"
	// Client forged 1.1.1.1; our proxy appended the real 203.0.113.7.
	req.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.7")

	if got := New(Config{}, nil, log).clientIP(req); got != "10.0.0.2" {
		t.Errorf("without TrustProxy = %s, want remote addr", got)
	}
	if got := New(Config{TrustProxy: true}, nil, log).clientIP(req); got != "203.0.113.7" {
		t.Errorf("with TrustProxy = %s, want the proxy-appended address", got)
	}
}

func TestRateLimiter(t *testing.T) {
	s := New(Config{AIPerMinute: 1, AIBurst: 2}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if !s.allowAI("1.2.3.4") || !s.allowAI("1.2.3.4") {
		t.Fatal("burst should allow 2")
	}
	if s.allowAI("1.2.3.4") {
		t.Error("third request should be limited")
	}
	if !s.allowAI("5.6.7.8") {
		t.Error("other IPs have their own bucket")
	}
}
