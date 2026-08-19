package idgen

import "github.com/Bz-Lxt/chunkrelay/clock"

// Many 批量生成 n 个以 prefix 为前缀的 ID，n 非正则返回 nil。
func Many(prefix string, n int, clk clock.Clock) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, clk))
	}
	return out
}

// Distinct 检查一列 ID 是否两两不同，用于并发会话 ID 校验。
func Distinct(ids []string) bool {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return false
		}
		seen[id] = struct{}{}
	}
	return true
}

// FilterHexish 只保留形如摘要的串，丢弃明显非法项。
func FilterHexish(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if IsHexish(id) {
			out = append(out, id)
		}
	}
	return out
}
