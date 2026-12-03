// Package slog provides helpers for deriving `log/slog` loggers decorated with details of HTTP requests.
package slog

import (
	"log/slog"
	"net/http"
)

// handlerOp records a `WithAttrs` or `WithGroup` call so it can be replayed on a different base handler.
type handlerOp func(slog.Handler) slog.Handler

// requestHandler is a `slog.Handler` that remembers the undecorated handler it was derived from, and
// any attributes or groups added afterwards, so that `LoggerWithRequest` can replace (rather than repeat)
// request attributes when it is called with a logger it has already decorated.
type requestHandler struct {
	slog.Handler
	base slog.Handler
	ops  []handlerOp
}

func (h *requestHandler) derive(op handlerOp) *requestHandler {

	ops := make([]handlerOp, len(h.ops), len(h.ops)+1)
	copy(ops, h.ops)

	return &requestHandler{
		Handler: op(h.Handler),
		base:    h.base,
		ops:     append(ops, op),
	}
}

// WithAttrs implements `slog.Handler`.
func (h *requestHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h.derive(func(b slog.Handler) slog.Handler { return b.WithAttrs(attrs) })
}

// WithGroup implements `slog.Handler`.
func (h *requestHandler) WithGroup(name string) slog.Handler {
	return h.derive(func(b slog.Handler) slog.Handler { return b.WithGroup(name) })
}

// LoggerWithRequest returns a `slog.Logger` instance with the following keys set: (HTTP) method, user agent, accept, path, remote addr and user ip.
// If 'logger' is nil `slog.Default()` is used. If 'logger' was itself returned by `LoggerWithRequest` (or derived from such a logger using
// `With` or `WithGroup`) its request attributes are replaced, not repeated, and anything added since is retained.
func LoggerWithRequest(req *http.Request, logger *slog.Logger) *slog.Logger {

	if logger == nil {
		logger = slog.Default()
	}

	base := logger.Handler()

	var ops []handlerOp

	rh, ok := base.(*requestHandler)

	if ok {
		base = rh.base
		ops = rh.ops
	}

	path := ""

	if req.URL != nil {
		path = req.URL.Path
	}

	attrs := []slog.Attr{
		slog.String("method", req.Method),
		slog.String("user agent", req.Header.Get("User-Agent")),
		slog.String("accept", req.Header.Get("Accept")),
		slog.String("path", path),
		slog.String("remote addr", req.RemoteAddr),
		slog.String("user ip", ReadUserIP(req)),
	}

	h := base.WithAttrs(attrs)

	for _, op := range ops {
		h = op(h)
	}

	return slog.New(&requestHandler{Handler: h, base: base, ops: ops})
}

// ReadUserIP returns the value of the `X-Real-Ip` or `X-Forwarded-For` headers (in that order) or the default remote address reported by 'req'.
func ReadUserIP(req *http.Request) string {

	addr := req.Header.Get("X-Real-Ip")

	if addr == "" {
		addr = req.Header.Get("X-Forwarded-For")
	}

	if addr == "" {
		addr = req.RemoteAddr
	}

	return addr
}
