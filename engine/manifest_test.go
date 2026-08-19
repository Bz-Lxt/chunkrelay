package engine

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/textutil"
)

// TestManifestCompletedSession 汇总已完成会话时附带拼合后的对象与摘要。
func TestManifestCompletedSession(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	body := []byte("manifest assembled payload here")
	chunks := textutil.Chunk(body, 8)
	sess, err := r.Start(context.Background(), "m.txt", int64(len(body)))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	for i, c := range chunks {
		if _, err := r.Part(context.Background(), sess.ID, i, c); err != nil {
			t.Fatalf("part %d: %v", i, err)
		}
	}
	obj, err := r.Complete(context.Background(), sess.ID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	m, err := r.Manifest(context.Background(), sess.ID)
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if m.Session.ID != sess.ID {
		t.Fatalf("session id %q != %q", m.Session.ID, sess.ID)
	}
	if m.Object == nil {
		t.Fatal("expected object for completed session")
	}
	if m.Object.Digest != obj.Digest {
		t.Fatalf("object digest %q != %q", m.Object.Digest, obj.Digest)
	}
	if m.ObjectDigest != obj.Digest {
		t.Fatalf("object digest echo %q != %q", m.ObjectDigest, obj.Digest)
	}
	if len(m.Parts) != len(chunks) {
		t.Fatalf("parts %d != %d", len(m.Parts), len(chunks))
	}
}
