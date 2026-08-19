package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bz-Lxt/chunkrelay/engine"
	"github.com/Bz-Lxt/chunkrelay/web"
)

// Server 是分块中继的 HTTP 入口，挂载运维页与一组 JSON 接口。
type Server struct {
	relay *engine.Relay
	addr  string
	http  *http.Server
}

// New 构造 Server 并注册路由，addr 为空时取 :8080。
func New(r *engine.Relay, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{relay: r, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/uploads", s.handleUploads)
	mux.HandleFunc("/v1/parts", s.handleParts)
	mux.HandleFunc("/v1/complete", s.handleComplete)
	mux.HandleFunc("/v1/progress", s.handleProgress)
	mux.HandleFunc("/v1/objects", s.handleObjects)
	mux.HandleFunc("/v1/objects/", s.handleObjectOne)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe 阻塞监听。
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Handler 暴露底层路由，便于测试用 httptest 直接驱动。
func (s *Server) Handler() http.Handler { return s.http.Handler }

// writeJSON 统一 JSON 响应。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeIndex 返回嵌入的运维页；嵌入资源为空时回落到内置兜底页。
func writeIndex(w http.ResponseWriter) {
	page := web.Index()
	if len(page) == 0 {
		serveFallback(w)
		return
	}
	w.Header().Set("Content-Type", web.ContentType())
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(page)
}
