package httpapi

import (
	"net/http"
	"strings"

	"github.com/Bz-Lxt/chunkrelay/types"
)

// handleManifest 返回某会话的汇总视图：会话状态、已登记分片索引，
// 以及会话已完成时拼合后的内容寻址对象。
func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeJSON(w, statusOf(types.ErrInvalid), map[string]string{"error": "empty id"})
		return
	}
	m, err := s.relay.Manifest(r.Context(), id)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// RegisterManifest 把 /v1/manifest 路由挂到 Server 已有的多路复用器上，
// 供命令行入口在装配阶段增量注册，避免改动核心路由表。
func (s *Server) RegisterManifest() {
	if mux, ok := s.http.Handler.(*http.ServeMux); ok {
		mux.HandleFunc("/v1/manifest", s.handleManifest)
	}
}
