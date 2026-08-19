package engine_test

import (
	"context"
	"sync"
	"testing"

	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/engine"
)

// TestConcurrentPartProgress 在同一会话上并发写多片后，进度镜像必须累计全部字节。
func TestConcurrentPartProgress(t *testing.T) {
	const (
		goroutines = 32
		partSize   = 64
	)
	dir := t.TempDir()
	r, err := engine.Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()

	body := make([]byte, partSize)
	sess, err := r.Start(context.Background(), "concurrent.bin", int64(goroutines*partSize))
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			if _, err := r.Part(context.Background(), sess.ID, idx, body); err != nil {
				t.Errorf("part %d: %v", idx, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	got, ok := r.Progress(context.Background(), sess.ID)
	if !ok {
		t.Fatalf("progress: session %q not found", sess.ID)
	}
	want := int64(goroutines * partSize)
	if got != want {
		t.Fatalf("progress received %d, want %d (concurrent parts lost updates)", got, want)
	}
}
