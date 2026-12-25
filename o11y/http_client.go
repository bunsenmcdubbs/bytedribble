package o11y

import (
	"log/slog"
	"net/http"
	"time"
)

type LoggedRoundTripper struct {
	rt  http.RoundTripper
	log *slog.Logger
}

func (l *LoggedRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if l.rt == nil {
		l.rt = http.DefaultTransport
	}
	start := time.Now()
	resp, err := l.rt.RoundTrip(req)
	latency := time.Since(start)
	if l.log == nil {
		l.log = slog.Default()
	}
	l.log.DebugContext(req.Context(), "HTTP Request", slog.String("url", req.URL.String()), slog.Int64("req_content_length", req.ContentLength), slog.Int("status_code", resp.StatusCode), slog.Int64("resp_content_length", resp.ContentLength), slog.Duration("latency", latency), slog.Any("error", err))
	return resp, err
}
