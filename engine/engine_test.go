package engine

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/chunkrelay/clock"
	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/digest"
	"github.com/Bz-Lxt/chunkrelay/partio"
	"github.com/Bz-Lxt/chunkrelay/textutil"
	"github.com/Bz-Lxt/chunkrelay/types"
)

// TestStartPartCompleteGet 走通开起会话→写分片→拼合→读取对象的主路径。
func TestStartPartCompleteGet(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	body := []byte("hello chunk relay, this is the assembled payload")
	sess, err := r.Start(context.Background(), "doc.txt", int64(len(body)))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if sess.ID == "" || sess.Status != types.StatusActive {
		t.Fatalf("session state %+v", sess)
	}
	chunks := textutil.Chunk(body, 16)
	for i, c := range chunks {
		p, err := r.Part(context.Background(), sess.ID, i, c)
		if err != nil {
			t.Fatalf("part %d: %v", i, err)
		}
		if p.Size != int64(len(c)) {
			t.Fatalf("part size %d != %d", p.Size, len(c))
		}
	}
	obj, err := r.Complete(context.Background(), sess.ID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if obj.Size != int64(len(body)) {
		t.Fatalf("object size %d != %d", obj.Size, len(body))
	}
	if obj.Digest != digest.Sum(body) {
		t.Fatalf("digest mismatch")
	}
	got, gotBody, err := r.Get(context.Background(), obj.Digest)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !bytes.Equal(gotBody, body) {
		t.Fatalf("body mismatch")
	}
	if got.Digest != obj.Digest {
		t.Fatalf("object digest mismatch")
	}
}

// TestCompleteMissingParts 验证缺片时 Complete 失败。
func TestCompleteMissingParts(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	body := []byte("twoparts0123456789")
	sess, err := r.Start(context.Background(), "m.txt", int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	chunks := textutil.Chunk(body, 10)
	if len(chunks) < 2 {
		t.Fatalf("need >=2 chunks, got %d", len(chunks))
	}
	// 写第 0 与第 2 片、跳过第 1 片，制造序号缺口。
	if _, err := r.Part(context.Background(), sess.ID, 0, chunks[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Part(context.Background(), sess.ID, 2, chunks[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Complete(context.Background(), sess.ID); err != types.ErrIncomplete {
		t.Fatalf("want incomplete, got %v", err)
	}
}

// TestCompleteSizeMismatch 验证序号连续但总字节不足时 Complete 失败。
func TestCompleteSizeMismatch(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	full := []byte("01234567890123456789")
	sess, err := r.Start(context.Background(), "s.txt", int64(len(full)))
	if err != nil {
		t.Fatal(err)
	}
	// 声明 20 字节，只写一片 10 字节、index 0 连续但总量不足。
	if _, err := r.Part(context.Background(), sess.ID, 0, []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Complete(context.Background(), sess.ID); err != types.ErrSize {
		t.Fatalf("want size mismatch, got %v", err)
	}
}

// TestAbortCleansParts 验证放弃会话后磁盘分片被清掉。
func TestAbortCleansParts(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	body := []byte("abort-me payload here")
	sess, err := r.Start(context.Background(), "a.txt", int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	chunks := textutil.Chunk(body, 8)
	for i, c := range chunks {
		if _, err := r.Part(context.Background(), sess.ID, i, c); err != nil {
			t.Fatal(err)
		}
	}
	partsDir := config.PartsDir(dir)
	// 写完后磁盘上应有分片文件。
	idxs, err := partio.Indices(partsDir, sess.ID)
	if err != nil || len(idxs) == 0 {
		t.Fatalf("expected parts on disk, got %v %v", idxs, err)
	}
	if err := r.Abort(context.Background(), sess.ID); err != nil {
		t.Fatalf("abort: %v", err)
	}
	// 放弃后分片目录应被清除。
	if _, err := os.Stat(filepath.Join(partsDir, sess.ID)); !os.IsNotExist(err) {
		t.Fatalf("expected session parts removed, got %v", err)
	}
	// 会话记录也应不存在。
	if _, err := r.GetSession(context.Background(), sess.ID); err != types.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

// TestAbortOnCompleted 验证对已完成会话调用 Abort 返回冲突错误。
func TestAbortOnCompleted(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	body := []byte("complete then abort")
	sess, err := r.Start(context.Background(), "c.txt", int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Part(context.Background(), sess.ID, 0, body); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Complete(context.Background(), sess.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.Abort(context.Background(), sess.ID); err != types.ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
}

// TestCanceledWrite 不落盘即返回可识别的取消错误。
func TestCanceledWrite(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Start(ctx, "x.txt", 10); err != types.ErrCanceled {
		t.Fatalf("start want canceled, got %v", err)
	}
	if _, err := r.Part(ctx, "any", 0, []byte("x")); err != types.ErrCanceled {
		t.Fatalf("part want canceled, got %v", err)
	}
	if err := r.Abort(ctx, "any"); err != types.ErrCanceled {
		t.Fatalf("abort want canceled, got %v", err)
	}
	// 已取消的写不应在库或磁盘留下记录。
	if n, _ := r.db.CountSessions(context.Background(), ""); n != 0 {
		t.Fatalf("expected no sessions, got %d", n)
	}
}

// TestReplayRecoversCommit 验证重新 Open 同一目录后最后一次成功提交仍可见。
func TestReplayRecoversCommit(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("recoverable assembled object")
	sess, err := r.Start(context.Background(), "r.txt", int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Part(context.Background(), sess.ID, 0, body); err != nil {
		t.Fatal(err)
	}
	obj, err := r.Complete(context.Background(), sess.ID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}

	// 重新打开，重放 WAL 后对象仍可取。
	r2, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	got, gotBody, err := r2.Get(context.Background(), obj.Digest)
	if err != nil {
		t.Fatalf("get after reopen: %v", err)
	}
	if !bytes.Equal(gotBody, body) {
		t.Fatalf("body mismatch after reopen")
	}
	if got.Origin != "r.txt" {
		t.Fatalf("origin %q", got.Origin)
	}
	// 会话状态应为已完成。
	s2, err := r2.GetSession(context.Background(), sess.ID)
	if err != nil || s2.Status != types.StatusCompleted {
		t.Fatalf("session state after reopen %+v %v", s2, err)
	}
}

// TestParallelNoRace 验证同一打开实例上并行调用不产生数据竞争。
func TestParallelNoRace(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body := []byte("parallelpayload-" + string(rune('a'+i)))
			sess, err := r.Start(context.Background(), "p.txt", int64(len(body)))
			if err != nil {
				t.Errorf("start %d: %v", i, err)
				return
			}
			if _, err := r.Part(context.Background(), sess.ID, 0, body); err != nil {
				t.Errorf("part %d: %v", i, err)
				return
			}
			if _, err := r.Complete(context.Background(), sess.ID); err != nil {
				t.Errorf("complete %d: %v", i, err)
				return
			}
			_ = r.Stats()
		}(i)
	}
	wg.Wait()
	// 12 个会话应全部完成。
	if got := r.Stats()["completed"]; got != 12 {
		t.Fatalf("completed %d != 12", got)
	}
}

// TestInvalidStart 验证非法入参被拒绝。
func TestInvalidStart(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := r.Start(context.Background(), "", 10); err != types.ErrInvalid {
		t.Fatalf("empty name want invalid, got %v", err)
	}
	if _, err := r.Start(context.Background(), "ok", 0); err != types.ErrInvalid {
		t.Fatalf("zero size want invalid, got %v", err)
	}
	if _, err := r.Start(context.Background(), "ok", -1); err != types.ErrInvalid {
		t.Fatalf("neg size want invalid, got %v", err)
	}
}

// TestGetUnknown 验证取不存在的对象返回 NotFound。
func TestGetUnknown(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, _, err := r.Get(context.Background(), "deadbeef"); err != types.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

// TestClockBeijing 验证默认时钟落在北京时间。
func TestClockBeijing(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	now := r.Clock().Now()
	_, offset := now.Zone()
	if offset != int(clock.Offset/time.Second) {
		t.Fatalf("offset %d != %d", offset, int(clock.Offset/time.Second))
	}
}
