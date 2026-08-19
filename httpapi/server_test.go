package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/engine"
)

// TestHealthIndex 覆盖健康探针与运维页两个公开端点。
func TestHealthIndex(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := New(r, ":0")

	rr := get(t, s, "/health")
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}

	rr = get(t, s, "/")
	if rr.Code != 200 {
		t.Fatalf("index %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("chunkrelay")) {
		t.Fatalf("index body missing title: %s", rr.Body.String())
	}
}

// TestUploadPartCompleteObject 走通 HTTP 上的开起→写片→完成→读取对象。
func TestUploadPartCompleteObject(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := New(r, ":0")

	body := []byte("http assembled payload 0123456789")
	// 开起会话。
	rr := post(t, s, "/v1/uploads", `{"name":"h.txt","size":`+strconv.Itoa(len(body))+`}`)
	if rr.Code != 201 {
		t.Fatalf("upload %d %s", rr.Code, rr.Body.String())
	}
	sess := struct {
		ID string `json:"id"`
	}{}
	if err := decodeJSON(rr.Body, &sess); err != nil {
		t.Fatal(err)
	}
	if sess.ID == "" {
		t.Fatal("empty session id")
	}
	// 写分片。
	rr = postRaw(t, s, "/v1/parts?id="+sess.ID+"&index=0", body)
	if rr.Code != 201 {
		t.Fatalf("part %d %s", rr.Code, rr.Body.String())
	}
	// 完成。
	rr = post(t, s, "/v1/complete?id="+sess.ID, "")
	if rr.Code != 200 {
		t.Fatalf("complete %d %s", rr.Code, rr.Body.String())
	}
	obj := struct {
		Digest string `json:"digest"`
	}{}
	if err := decodeJSON(rr.Body, &obj); err != nil {
		t.Fatal(err)
	}
	// 读取对象正文。
	rr = get(t, s, "/v1/objects/"+obj.Digest)
	if rr.Code != 200 {
		t.Fatalf("object %d %s", rr.Code, rr.Body.String())
	}
	if !bytes.Equal(rr.Body.Bytes(), body) {
		t.Fatalf("object body mismatch %q", rr.Body.String())
	}
}

// TestAbortViaHTTP 验证放弃会话接口可用。
func TestAbortViaHTTP(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := New(r, ":0")

	rr := post(t, s, "/v1/uploads", `{"name":"a.txt","size":12}`)
	if rr.Code != 201 {
		t.Fatalf("upload %d", rr.Code)
	}
	sess := struct {
		ID string `json:"id"`
	}{}
	if err := decodeJSON(rr.Body, &sess); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodDelete, "/v1/uploads?id="+sess.ID, nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("abort %d %s", rec.Code, rec.Body.String())
	}
}

// TestStats 端点返回计数快照。
func TestStats(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := New(r, ":0")
	rr := get(t, s, "/v1/stats")
	if rr.Code != 200 {
		t.Fatalf("stats %d", rr.Code)
	}
}

// TestNotFound 验证未知路径返回 404。
func TestNotFound(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := New(r, ":0")
	rr := get(t, s, "/no-such-path")
	if rr.Code != 404 {
		t.Fatalf("want 404 got %d", rr.Code)
	}
}

func get(t *testing.T, s *Server, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	return rr
}

func post(t *testing.T, s *Server, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	return postRaw(t, s, target, []byte(body))
}

func postRaw(t *testing.T, s *Server, target string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	return rr
}

func decodeJSON(r io.Reader, v any) error {
	return json.NewDecoder(r).Decode(v)
}
