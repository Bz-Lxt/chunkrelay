package wal

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAppendReplay 验证写入的记录可被重放读回且序号单调。
func TestAppendReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "j.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i, op := range []string{OpStart, OpPart, OpComplete} {
		if err := j.Append(Record{Op: op, Body: []byte(`{"i":` + itoaB(i) + `}`)}); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	recs, err := ReplayFile(path)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if len(recs) != 3 {
		t.Fatalf("want 3 records, got %d", len(recs))
	}
	if !Intact(recs) {
		t.Fatal("not intact")
	}
	if recs[2].Seq != 3 || recs[2].Op != OpComplete {
		t.Fatalf("last record %+v", recs[2])
	}
}

// TestReopenSeq 验证重新打开后序号从上次继续。
func TestReopenSeq(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "j.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := j.Append(Record{Op: OpStart}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	j2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j2.Close()
	if got := j2.NextSeq(); got != 4 {
		t.Fatalf("seq after reopen %d != 4", got)
	}
}

// TestTruncatePrefix 验证截断后旧记录被丢弃、新记录保留。
func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "j.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i := 0; i < 5; i++ {
		if err := j.Append(Record{Op: OpPart}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.TruncatePrefix(4); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("want 2 records after truncate, got %d", len(recs))
	}
	if recs[0].Seq != 4 {
		t.Fatalf("first seq %d != 4", recs[0].Seq)
	}
}

// TestReplayMissing 验证日志文件不存在时重放返回空无错。
func TestReplayMissing(t *testing.T) {
	recs, err := ReplayFile(filepath.Join(t.TempDir(), "absent.wal"))
	if err != nil {
		t.Fatalf("replay missing: %v", err)
	}
	if recs != nil {
		t.Fatalf("want nil, got %v", recs)
	}
}

func itoaB(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// TestFrameRoundTrip 验证编码解码往返。
func TestFrameRoundTrip(t *testing.T) {
	in := Record{Op: OpPart, Seq: 7, Body: []byte(`{"k":"v"}`), Stamp: "2026-01-01 00:00:00"}
	frame, err := Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	if out.Op != in.Op || out.Seq != in.Seq || string(out.Body) != string(in.Body) {
		t.Fatalf("round trip mismatch %+v vs %+v", in, out)
	}
}

// TestDecodeBadMagic 验证魔数错误时解码失败。
func TestDecodeBadMagic(t *testing.T) {
	if _, err := Decode([]byte{0, 0, 0, 0, 0, 0, 0, 0}); err == nil {
		t.Fatal("want bad magic error")
	}
}

// TestCountByOp 验证按操作种类计数。
func TestCountByOp(t *testing.T) {
	recs := []Record{{Op: OpStart}, {Op: OpPart}, {Op: OpPart}, {Op: OpComplete}}
	got := CountByOp(recs)
	if got[OpPart] != 2 || got[OpStart] != 1 || got[OpComplete] != 1 {
		t.Fatalf("counts %+v", got)
	}
}

// ensure os import used.
var _ = os.ErrNotExist
