package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"starter/common/result"
)

type requestKey struct{}

type requestLog struct {
	route, code string
	status      int
	panicked    bool
}

// Gin redirects bypass the engine's middleware. Keep tracing outside the engine.
func Requests(engine *gin.Engine) http.Handler {
	origin := http.NewCrossOriginProtection()
	engine.Use(func(c *gin.Context) {
		entry := c.Request.Context().Value(requestKey{}).(*requestLog)
		entry.route = c.FullPath()
		defer func() {
			if recover() != nil {
				entry.panicked = true
				c.Abort()
				if !c.Writer.Written() {
					h := c.Writer.Header()
					h.Del("Content-Length")
					h.Del("Content-Type")
					h.Del("Content-Disposition")
					h.Del("Set-Cookie")
					result.Internal(c)
				}
			}
			entry.status = c.Writer.Status()
			entry.code = c.GetString("errorCode")
		}()
		c.Next()
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := uuid.NewString()
		w.Header().Set(result.RequestIDHeader, id)
		entry := &requestLog{}
		if origin.Check(r) != nil {
			entry.status, entry.code = 403, "CROSS_ORIGIN_DENIED"
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(entry.status)
			json.NewEncoder(w).Encode(result.ErrorBody(entry.status, entry.code, "禁止跨站请求", id))
		} else {
			engine.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestKey{}, entry)))
			if entry.status == 0 {
				entry.status = http.StatusTemporaryRedirect
				if r.Method == http.MethodGet {
					entry.status = http.StatusMovedPermanently
				}
			}
		}
		level := slog.LevelInfo
		if entry.status >= 500 || entry.panicked {
			level = slog.LevelError
		}
		method := r.Method
		switch method {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE":
		default:
			method = "OTHER"
		}
		slog.Log(r.Context(), level, "HTTP 请求", "requestId", id, "method", method, "route", entry.route,
			"status", entry.status, "durationMs", float64(time.Since(start).Microseconds())/1000,
			"errorCode", entry.code, "panic", entry.panicked)
	})
}
