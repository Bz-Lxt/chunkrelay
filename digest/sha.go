package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum 返回 body 的 sha256 十六进制摘要，用作内容寻址键。
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString 是 Sum 的字符串便捷版本。
func SumString(s string) string { return Sum([]byte(s)) }

// Mix64 把多段字节混合成一个 64 位无符号值，用于派生稳定 ID。
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// Chain 把上一摘要与下一内容串联再求摘要，构成可校验的摘要链。
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// ChainFrom 对一列值顺序求摘要链，返回终点摘要；空列返回空串。
func ChainFrom(values []string) string {
	if len(values) == 0 {
		return ""
	}
	acc := values[0]
	for i := 1; i < len(values); i++ {
		acc = Chain(acc, values[i])
	}
	return acc
}

// CRC32 是一个不依赖标准库 hash/crc32 的简易实现，用于段文件快速校验。
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}
