package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode 把字节串编码为小写十六进制字符串。
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode 把十六进制字符串还原为字节，长度为奇数或含非法字符时报错。
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short 截取摘要前 n 个字符，用于日志与运维页展示；n 非正或串偏短则原样返回。
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold 忽略大小写与首尾空白比较两个十六进制摘要是否相同。
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// Normalize 把任意输入串压成小写、去空白后的纯十六进制串，便于做键归一。
func Normalize(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex 在串短于 n 时右侧补 0 至长度 n，超出则截断。
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}
