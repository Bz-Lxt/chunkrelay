package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/engine"
	"github.com/Bz-Lxt/chunkrelay/httpapi"
)

// TestUnknownTargetReturnsNotFoundStatus 断言：对一个从未落盘的内容寻址对象，
// 或一个从未开启的上传会话发起请求时，服务必须把领域层「不存在」语义收敛成
// 404，而不是把它升级成 500 服务端故障外泄。调用方据此才能区分「目标不存在」
// 与「服务端真的出了故障」。
func TestUnknownTargetReturnsNotFoundStatus(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	srv := httpapi.New(r, ":0")

	// 读取一个从未落盘的对象摘要：应回 404，而非 500。
	req := httptest.NewRequest(http.MethodGet, "/v1/objects/deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get unknown object: want 404, got %d (body=%s)", rec.Code, rec.Body.String())
	}

	// 对一个从未开启的会话拼合：同样应回 404。
	req2 := httptest.NewRequest(http.MethodPost, "/v1/complete?id=no-such-session", nil)
	rec2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("complete unknown session: want 404, got %d (body=%s)", rec2.Code, rec2.Body.String())
	}
}
