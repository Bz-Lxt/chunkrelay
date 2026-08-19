package textutil

import "strings"

// Clip 去首尾空白后在不超过 n 字节处截断；n 非正或串偏短则原样返回。
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty 报告去空白后是否仍有内容。
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// SafeName 把任意对象名压成文件系统安全的 ASCII 串，空名回落为 "untitled"。
func SafeName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "untitled"
	}
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
			out = append(out, c)
		default:
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "untitled"
	}
	return string(out)
}

// SplitCSV 按逗号切分并去空白与空项。
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV 把多段去空白后的非空串用逗号拼回。
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}
