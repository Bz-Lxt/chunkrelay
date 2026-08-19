package textutil

import (
	"bytes"
	"testing"
)

// TestChunkConcat 验证切分后拼回与原串一致。
func TestChunkConcat(t *testing.T) {
	body := []byte("abcdefghijklmnopqrstuvwxyz0123456789")
	parts := Chunk(body, 10)
	if len(parts) != 4 {
		t.Fatalf("want 4 parts, got %d", len(parts))
	}
	if !bytes.Equal(Concat(parts), body) {
		t.Fatal("concat mismatch")
	}
}

// TestChunkEmpty 验证空串切分返回 nil。
func TestChunkEmpty(t *testing.T) {
	if parts := Chunk(nil, 10); parts != nil {
		t.Fatalf("want nil, got %v", parts)
	}
}

// TestChunkDefaultSize 验证 size 非正时取默认 4096。
func TestChunkDefaultSize(t *testing.T) {
	body := make([]byte, 5000)
	parts := Chunk(body, 0)
	if len(parts) != 2 {
		t.Fatalf("want 2 parts with default size, got %d", len(parts))
	}
}

// TestClip 验证截断与去空白。
func TestClip(t *testing.T) {
	if got := Clip("  hello  ", 100); got != "hello" {
		t.Fatalf("clip trim: %q", got)
	}
	if got := Clip("hello world", 5); got != "hello" {
		t.Fatalf("clip trunc: %q", got)
	}
}

// TestSafeName 验证对象名压成文件系统安全串。
func TestSafeName(t *testing.T) {
	if got := SafeName(""); got != "untitled" {
		t.Fatalf("empty name: %q", got)
	}
	if got := SafeName("a/b:c?d"); got != "a_b_c_d" {
		t.Fatalf("unsafe name: %q", got)
	}
}

// TestSplitJoinCSV 验证 CSV 切分与拼回。
func TestSplitJoinCSV(t *testing.T) {
	out := SplitCSV("a, b ,, c")
	if len(out) != 3 || out[0] != "a" || out[2] != "c" {
		t.Fatalf("split csv %v", out)
	}
	if got := JoinCSV([]string{"a", " ", "b"}); got != "a,b" {
		t.Fatalf("join csv %q", got)
	}
}

// TestTotalSize 验证不分配拼接的累计。
func TestTotalSize(t *testing.T) {
	parts := [][]byte{[]byte("aa"), []byte("bbb")}
	if got := TotalSize(parts); got != 5 {
		t.Fatalf("total size %d != 5", got)
	}
}

// TestIndices 验证序号区间生成。
func TestIndices(t *testing.T) {
	if Indices(0) != nil {
		t.Fatal("indices 0 should be nil")
	}
	got := Indices(3)
	if len(got) != 3 || got[0] != 0 || got[2] != 2 {
		t.Fatalf("indices %v", got)
	}
}
