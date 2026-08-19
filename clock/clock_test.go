package clock

import (
	"testing"
	"time"
)

// TestBeijingZone 验证默认时钟落在北京时区。
func TestBeijingZone(t *testing.T) {
	c := Beijing{}
	now := c.Now()
	_, offset := now.Zone()
	if offset != int(Offset/time.Second) {
		t.Fatalf("offset %d != %d", offset, int(Offset/time.Second))
	}
}

// TestFixed 验证恒定时钟。
func TestFixed(t *testing.T) {
	tt := time.Date(2026, 1, 2, 3, 4, 5, 0, UTC())
	f := Fixed{T: tt}
	if !f.Now().Equal(tt.In(Zone())) {
		t.Fatal("fixed clock mismatch")
	}
}

// TestStepMonotonic 验证步进时钟严格递增。
func TestStepMonotonic(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, Zone())
	s := NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	c := s.Now()
	if !a.Before(b) || !b.Before(c) {
		t.Fatalf("step not monotonic %v %v %v", a, b, c)
	}
}

// TestFormatParse 验证格式化与解析往返。
func TestFormatParse(t *testing.T) {
	tt := time.Date(2026, 8, 19, 14, 6, 0, 0, Zone())
	s := Format(tt)
	if s != "2026-08-19 14:06:00" {
		t.Fatalf("format %q", s)
	}
	got, err := Parse(s)
	if err != nil || !got.Equal(tt) {
		t.Fatalf("parse %v %v", got, err)
	}
}

// TestParseEmpty 验证空串解析为零值无错。
func TestParseEmpty(t *testing.T) {
	got, err := Parse("")
	if err != nil || !got.IsZero() {
		t.Fatalf("parse empty %v %v", got, err)
	}
}

// TestFormatZero 验证零值格式化为空串。
func TestFormatZero(t *testing.T) {
	if Format(time.Time{}) != "" {
		t.Fatal("zero should format empty")
	}
}

// TestSince 验证经过时长计算，零值返回 0。
func TestSince(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 10, 0, Zone())
	prev := time.Date(2026, 1, 1, 0, 0, 0, 0, Zone())
	if Since(now, prev) != 10*time.Second {
		t.Fatal("since mismatch")
	}
	if Since(time.Time{}, prev) != 0 {
		t.Fatal("since zero now should be 0")
	}
}

// UTC 返回 UTC 时区，仅供测试用。
func UTC() *time.Location { return time.UTC }
