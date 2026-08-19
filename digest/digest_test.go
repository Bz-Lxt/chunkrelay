package digest

import "testing"

// TestSumKnown 验证 sha256 摘要与已知向量一致。
func TestSumKnown(t *testing.T) {
	got := SumString("hello")
	want := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got != want {
		t.Fatalf("sum mismatch %s != %s", got, want)
	}
}

// TestSumEmpty 验证空串摘要非空且稳定。
func TestSumEmpty(t *testing.T) {
	a := SumString("")
	b := SumString("")
	if a != b || a == "" {
		t.Fatalf("empty sum unstable %q", a)
	}
}

// TestDecodeRoundTrip 验证十六进制编解码往返。
func TestDecodeRoundTrip(t *testing.T) {
	in := []byte{0xde, 0xad, 0xbe, 0xef}
	enc := Encode(in)
	out, err := Decode(enc)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 4 || out[0] != 0xde || out[3] != 0xef {
		t.Fatalf("decode mismatch %x", out)
	}
}

// TestDecodeOdd 验证奇数长度拒绝。
func TestDecodeOdd(t *testing.T) {
	if _, err := Decode("abc"); err == nil {
		t.Fatal("want odd length error")
	}
}

// TestNormalize 验证大小写与空白归一。
func TestNormalize(t *testing.T) {
	if got := Normalize("  ABCDEF0  "); got != "abcdef0" {
		t.Fatalf("normalize %q", got)
	}
}

// TestChainFold 验证摘要链与折叠稳定且非空。
func TestChainFold(t *testing.T) {
	if Chain("", "") == "" {
		t.Fatal("chain should be non-empty")
	}
	if Fold([]string{"a", "b", "c"}) == "" {
		t.Fatal("fold should be non-empty")
	}
}

// TestVerifyAll 验证逐片摘要校验。
func TestVerifyAll(t *testing.T) {
	parts := [][]byte{[]byte("x"), []byte("y")}
	sums := SumAll(parts)
	if !VerifyAll(parts, sums) {
		t.Fatal("verify should pass")
	}
	if VerifyAll(parts, []string{"a", "b"}) {
		t.Fatal("verify should fail on bad sums")
	}
}

// TestCRC32 验证 CRC32 对同一输入稳定。
func TestCRC32(t *testing.T) {
	if CRC32(nil) != CRC32(nil) {
		t.Fatal("crc32 should be stable")
	}
	if CRC32([]byte("a")) == CRC32([]byte("b")) {
		t.Fatal("crc32 should differ for different input")
	}
}
