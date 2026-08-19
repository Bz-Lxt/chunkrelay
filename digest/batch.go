package digest

// SumAll 对一列字节串分别求摘要，常用于分片批校验。
func SumAll(parts [][]byte) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, Sum(p))
	}
	return out
}

// VerifyAll 校验每一片字节串是否与给定摘要逐一匹配，长度不一致即判失败。
func VerifyAll(parts [][]byte, sums []string) bool {
	if len(parts) != len(sums) {
		return false
	}
	for i, p := range parts {
		if Sum(p) != sums[i] {
			return false
		}
	}
	return true
}

// Fold 把一列摘要按顺序折叠成单一摘要，用于整体指纹。
func Fold(sums []string) string {
	return ChainFrom(sums)
}
