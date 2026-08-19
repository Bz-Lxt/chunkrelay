package partio

import (
	"os"
	"path/filepath"
	"testing"
)

// TestWriteReadRoundTrip 验证分片写入与读回一致，且采用临时文件改名不留半成品。
func TestWriteReadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	body := []byte("a piece of the payload")
	if err := Write(dir, "sess1", 0, body); err != nil {
		t.Fatal(err)
	}
	if !Exists(dir, "sess1", 0) {
		t.Fatal("part should exist")
	}
	got, err := Read(dir, "sess1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Fatalf("body mismatch %q", got)
	}
	// 临时文件不应残留。
	if _, err := os.Stat(filepath.Join(dir, "sess1", "0000000000.part.tmp")); !os.IsNotExist(err) {
		t.Fatalf("temp file should be gone: %v", err)
	}
}

// TestIndicesContiguous 验证按序号升序列出并判定连续。
func TestIndicesContiguous(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, "s", 0, []byte("0")); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, "s", 1, []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, "s", 2, []byte("2")); err != nil {
		t.Fatal(err)
	}
	idxs, err := Indices(dir, "s")
	if err != nil {
		t.Fatal(err)
	}
	if !Contiguous(idxs) || len(idxs) != 3 {
		t.Fatalf("contiguous check failed: %v", idxs)
	}
}

// TestIndicesNotContiguous 验证有缺口时判定不连续且 FirstGap 正确。
func TestIndicesNotContiguous(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, "s", 0, []byte("0")); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, "s", 2, []byte("2")); err != nil {
		t.Fatal(err)
	}
	idxs, err := Indices(dir, "s")
	if err != nil {
		t.Fatal(err)
	}
	if Contiguous(idxs) {
		t.Fatal("should not be contiguous")
	}
	if g := FirstGap(idxs); g != 1 {
		t.Fatalf("first gap %d != 1", g)
	}
}

// TestReadAllSorted 验证按序读回多片并拼合。
func TestReadAllSorted(t *testing.T) {
	dir := t.TempDir()
	parts := [][]byte{[]byte("aaa"), []byte("bbb"), []byte("ccc")}
	for i, p := range parts {
		if err := Write(dir, "s", i, p); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ReadAll(dir, "s")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || string(got[0]) != "aaa" || string(got[2]) != "ccc" {
		t.Fatalf("read all order mismatch %v", got)
	}
}

// TestRemoveSession 验证删除会话目录后不存在。
func TestRemoveSession(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, "s", 0, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSession(dir, "s"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "s")); !os.IsNotExist(err) {
		t.Fatalf("session dir should be gone: %v", err)
	}
}

// TestObjectWriteRead 验证对象正文写入与读取。
func TestObjectWriteRead(t *testing.T) {
	dir := t.TempDir()
	body := []byte("the assembled object body")
	if err := WriteObject(dir, "digest123", body); err != nil {
		t.Fatal(err)
	}
	if !ObjectExists(dir, "digest123") {
		t.Fatal("object should exist")
	}
	got, err := ReadObject(dir, "digest123")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Fatalf("body mismatch %q", got)
	}
}
