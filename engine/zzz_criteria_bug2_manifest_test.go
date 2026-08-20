package engine_test

// 运行命令：go test ./engine -count=1 -race -run '^TestManifestIncompleteSessionNoCrash$' -v -timeout 120s

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/engine"
	"github.com/Bz-Lxt/chunkrelay/types"
)

// 取一个尚未拼合完成的会话的汇总视图必须优雅返回：对象字段为空且不使进程崩溃。
func TestManifestIncompleteSessionNoCrash(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()
	sess, err := r.Start(context.Background(), "probe.txt", 32)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := r.Part(context.Background(), sess.ID, 0, []byte("0123456789abcdef")); err != nil {
		t.Fatalf("part: %v", err)
	}
	var (
		m   types.Manifest
		got error
	)
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("Manifest on incomplete session crashed instead of returning: %v", rec)
			}
		}()
		m, got = r.Manifest(context.Background(), sess.ID)
	}()
	if got != nil {
		t.Fatalf("manifest err: %v", got)
	}
	if m.Object != nil {
		t.Fatalf("expected nil object for incomplete session, got %+v", m.Object)
	}
	if m.Session.ID != sess.ID {
		t.Fatalf("session id %q != %q", m.Session.ID, sess.ID)
	}
	if len(m.Parts) != 1 {
		t.Fatalf("parts %d != 1", len(m.Parts))
	}
}
