// Package handler 实现 HTTP 处理器层。
package handler

import (
	"errors"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"cacheservice/internal/config"
	"cacheservice/internal/model"
	"cacheservice/internal/service"
	"cacheservice/internal/store"
	"cacheservice/pkg/httpx"
	"cacheservice/pkg/logger"
)

type Server struct {
	svc *service.Service
	log *logger.Logger
	cfg *config.Config
}

func NewServer(svc *service.Service, log *logger.Logger, cfg *config.Config) *Server {
	return &Server{svc: svc, log: log, cfg: cfg}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	s.registerNamespaceRoutes(mux)
	s.registerCacheEntryRoutes(mux)
	s.registerEvictionPolicyRoutes(mux)
	s.registerCacheNodeRoutes(mux)
	s.registerHitStatRoutes(mux)
	s.registerInvalidationLogRoutes(mux)
	s.registerAuditLogRoutes(mux)
	s.registerCacheWarmupRoutes(mux)
	s.registerNodeShardRoutes(mux)
	s.registerCacheAlertRoutes(mux)
	s.registerCacheBackupRoutes(mux)
	s.registerCacheConfigRoutes(mux)
	s.registerExportRoutes(mux)
	return s.rateLimitMiddleware(s.authMiddleware(s.loggingMiddleware(s.recoveryMiddleware(mux))))
}

func (s *Server) maxPageSize() int {
	if s.cfg != nil && s.cfg.MaxPageSize > 0 {
		return s.cfg.MaxPageSize
	}
	return 100
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Infof("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Errorf("panic: %v\n%s", rec, debug.Stack())
				httpx.InternalError(w, "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" ||
			r.URL.Path == "/favicon.ico" || r.URL.Path == "/static/" ||
			(r.URL.Path != "/" && !isAPIPath(r.URL.Path)) {
			next.ServeHTTP(w, r)
			return
		}
		token := r.Header.Get("X-API-Key")
		if token == "" {
			token = r.URL.Query().Get("api_key")
		}
		if token != s.cfg.APIKey {
			httpx.Unauthorized(w, "API Key 无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isAPIPath(path string) bool {
	return len(path) >= 4 && path[:4] == "/api"
}

type rateLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
	limit    int
	window   time.Duration
}

var globalLimiter = &rateLimiter{
	requests: make(map[string][]time.Time),
	limit:    100,
	window:   time.Minute,
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAPIPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		client := r.RemoteAddr
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			client = xff
		}
		now := time.Now()
		globalLimiter.mu.Lock()
		times := globalLimiter.requests[client]
		var valid []time.Time
		for _, t := range times {
			if now.Sub(t) < globalLimiter.window {
				valid = append(valid, t)
			}
		}
		if len(valid) >= globalLimiter.limit {
			globalLimiter.requests[client] = valid
			globalLimiter.mu.Unlock()
			httpx.Error(w, http.StatusTooManyRequests, 429, "请求过于频繁")
			return
		}
		globalLimiter.requests[client] = append(valid, now)
		globalLimiter.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case model.IsValidationError(err):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, store.ErrNotFound):
		httpx.NotFound(w, err.Error())
	case errors.Is(err, store.ErrConflict):
		httpx.Conflict(w, err.Error())
	default:
		httpx.InternalError(w, err.Error())
	}
}
