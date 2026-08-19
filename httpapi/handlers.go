package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/chunkrelay/types"
)

// handleHealth 健康探针，恒返回 200 与 ok。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleIndex 运维页；非根路径返回 404。
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	writeIndex(w)
}

// handleStats 返回运维计数。
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.relay.Stats())
}

// handleUploads 处理开启会话(POST)、放弃会话(DELETE)、列出会话(GET)。
func (s *Server) handleUploads(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var in struct {
			Name string `json:"name"`
			Size int64  `json:"size"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err != io.EOF {
			writeJSON(w, statusOf(types.ErrInvalid), map[string]string{"error": err.Error()})
			return
		}
		sess, err := s.relay.Start(r.Context(), in.Name, in.Size)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, sess)
	case http.MethodDelete:
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if err := s.relay.Abort(r.Context(), id); err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "aborted"})
	case http.MethodGet:
		status := r.URL.Query().Get("status")
		list, err := s.relay.ListSessions(r.Context(), status)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, list)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
	}
}

// handleParts 上传一片分片，正文为请求体字节，id 与 index 取自查询串。
func (s *Server) handleParts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	index, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("index")))
	if err != nil {
		writeJSON(w, statusOf(types.ErrInvalid), map[string]string{"error": "bad index"})
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	part, err := s.relay.Part(r.Context(), id, index, body)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, part)
}

// handleComplete 拼合并校验会话，返回内容寻址对象。
func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	obj, err := s.relay.Complete(r.Context(), id)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, obj)
}

// handleProgress 返回某会话的内存累计已收字节数，用于轻量状态查询。
func (s *Server) handleProgress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeJSON(w, statusOf(types.ErrInvalid), map[string]string{"error": "empty id"})
		return
	}
	received, ok := s.relay.Progress(r.Context(), id)
	if !ok {
		writeJSON(w, statusOf(types.ErrNotFound), map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "received": received})
}

// handleObjects 列出对象索引。
func (s *Server) handleObjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := s.relay.ListObjects(r.Context(), limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleObjectOne 按摘要读取对象正文并原样返回。
func (s *Server) handleObjectOne(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	digestStr := strings.TrimPrefix(r.URL.Path, "/v1/objects/")
	if digestStr == "" {
		writeJSON(w, statusOf(types.ErrInvalid), map[string]string{"error": "empty digest"})
		return
	}
	obj, body, err := s.relay.Get(r.Context(), digestStr)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Object-Origin", obj.Origin)
	w.Header().Set("X-Object-Size", strconv.FormatInt(obj.Size, 10))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
