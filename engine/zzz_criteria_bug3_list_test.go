package engine_test

// 运行命令：go test ./engine -count=20 -race -run '^TestListObjects' -v -timeout 240s

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/Bz-Lxt/chunkrelay/clock"
	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/engine"
)

// mustStamp parses a Beijing-time stamp for use as a step clock start point.
func mustStamp(t *testing.T, s string) time.Time {
	t.Helper()
	got, err := clock.Parse(s)
	if err != nil {
		t.Fatalf("parse stamp %q: %v", s, err)
	}
	return got
}

// newRelay opens a fresh relay on a temp dir and injects a step clock so each
// subsequent write observes a strictly increasing timestamp; that keeps the
// newest-first ordering deterministic for the assertions below.
func newRelay(t *testing.T) *engine.Relay {
	t.Helper()
	clk := clock.NewStep(mustStamp(t, "2026-08-20 10:00:00"), time.Second)
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open relay: %v", err)
	}
	r.SetClock(clk)
	t.Cleanup(func() { _ = r.Close() })
	return r
}

// uploadObject uploads one single-part object and returns its content digest.
func uploadObject(t *testing.T, r *engine.Relay, ctx context.Context, name, payload string) string {
	t.Helper()
	body := []byte(payload)
	s, err := r.Start(ctx, name, int64(len(body)))
	if err != nil {
		t.Fatalf("start %q: %v", name, err)
	}
	if _, err := r.Part(ctx, s.ID, 0, body); err != nil {
		t.Fatalf("part %q: %v", name, err)
	}
	obj, err := r.Complete(ctx, s.ID)
	if err != nil {
		t.Fatalf("complete %q: %v", name, err)
	}
	return obj.Digest
}

// TestListObjectsReturnsRequestedLimit uploads more objects than a requested
// page limit and asserts the index returns exactly that many. A paged list
// that drops the trailing entry of each full page reports one fewer than the
// requested limit whenever the store holds more candidates than the limit.
func TestListObjectsReturnsRequestedLimit(t *testing.T) {
	r := newRelay(t)
	ctx := context.Background()

	const total = 5
	const limit = 3
	for i := 0; i < total; i++ {
		uploadObject(t, r, ctx, "o"+strconv.Itoa(i), "object-body-"+strconv.Itoa(i))
	}

	got, err := r.ListObjects(ctx, limit)
	if err != nil {
		t.Fatalf("list objects: %v", err)
	}
	if len(got) != limit {
		t.Fatalf("ListObjects(limit=%d) returned %d objects, want %d (got %+v)",
			limit, len(got), limit, got)
	}
}

// TestListObjectsSmallLimit repeats the check with a different shape so a
// page trim that is off by one is caught across more than one limit value.
func TestListObjectsSmallLimit(t *testing.T) {
	r := newRelay(t)
	ctx := context.Background()

	for i := 0; i < 4; i++ {
		uploadObject(t, r, ctx, "p"+strconv.Itoa(i), "page-item-"+strconv.Itoa(i))
	}

	got, err := r.ListObjects(ctx, 2)
	if err != nil {
		t.Fatalf("list objects: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ListObjects(limit=2) returned %d objects, want 2 (got %+v)", len(got), got)
	}
}

// TestListObjectsReturnsNewestPage asserts the page carries the most recently
// completed objects, not just the right count. With a step clock each upload
// gets a strictly later timestamp, so the newest page is the last completed.
func TestListObjectsReturnsNewestPage(t *testing.T) {
	r := newRelay(t)
	ctx := context.Background()

	digests := make([]string, 0, 5)
	for i := 0; i < 5; i++ {
		digests = append(digests, uploadObject(t, r, ctx, "n"+strconv.Itoa(i), "newest-body-"+strconv.Itoa(i)))
	}

	got, err := r.ListObjects(ctx, 3)
	if err != nil {
		t.Fatalf("list objects: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("ListObjects(limit=3) returned %d objects, want 3 (got %+v)", len(got), got)
	}
	// newest-first page = the last 3 completed uploads
	want := map[string]bool{digests[2]: true, digests[3]: true, digests[4]: true}
	for _, o := range got {
		if !want[o.Digest] {
			t.Fatalf("ListObjects returned digest %q outside the newest page %v", o.Digest, want)
		}
	}
}
