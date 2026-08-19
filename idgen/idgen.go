package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/chunkrelay/clock"
	"github.com/Bz-Lxt/chunkrelay/digest"
)

// seq 是进程内单调递增计数器，使同一时钟刻度下的 ID 仍互不相同。
var seq uint64

// Next 以前缀、当前北京时间与进程计数器混合出 sha256 摘要作为 ID，
// 返回值是 64 位十六进制串，可直接用作文件名。
func Next(prefix string, clk clock.Clock) string {
	clk = clock.Resolve(clk)
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// ForName 给逻辑对象名生成一个稳定的会话级种子，便于复算摘要链。
func ForName(name string, clk clock.Clock) string {
	clk = clock.Resolve(clk)
	n := atomic.AddUint64(&seq, 1)
	return digest.SumString(name + "|" + clock.Format(clk.Now()) + "|" + uint64ToString(n))
}

// uint64ToString 是一个不依赖 strconv 的极小无符号整数串化。
func uint64ToString(n uint64) string {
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

// Short 取 ID 的前 16 位用于展示，完整串仍是内容寻址键。
func Short(id string) string { return digest.Short(id, 16) }

// IsHexish 判断串是否像十六进制摘要（长度至少 8 且仅含 0-9a-f）。
func IsHexish(s string) bool {
	if len(s) < 8 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
