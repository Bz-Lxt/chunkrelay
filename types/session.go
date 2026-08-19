package types

// Session 是一次分块上传会话的可观察状态。
type Session struct {
	// ID 是会话标识，由 Start 返回，后续 Part/Complete/Abort 都用它定位会话。
	ID string `json:"id"`
	// Name 是调用方在 Start 时声明的逻辑对象名。
	Name string `json:"name"`
	// Size 是调用方在 Start 时声明的目标对象总字节数，Complete 时据此校验。
	Size int64 `json:"size"`
	// Status 取 StatusActive / StatusCompleted / StatusAborted 之一。
	Status string `json:"status"`
	// Digest 仅在 Complete 成功后填入，是拼合后对象的 sha256 内容地址。
	Digest string `json:"digest,omitempty"`
	// Received 是已落盘分片字节数的累计值。
	Received int64 `json:"received"`
	// Parts 是已登记的分片序号个数，便于 Complete 前判断缺片。
	Parts int `json:"parts"`
	// Created / Updated 是 Asia/Shanghai 时区下的人类可读时间戳。
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// CloneSession 返回值副本，避免调用方意外共享底层字符串。
func CloneSession(s Session) Session { return s }

// IsTerminal 在会话已结束（完成或放弃）时为真，结束后续 Part 应被拒绝。
func IsTerminal(s Session) bool {
	return s.Status == StatusCompleted || s.Status == StatusAborted
}

// Part 描述一片已落盘分片的元数据，正文存放在 parts/ 目录。
type Part struct {
	SessionID string `json:"session_id"`
	Index     int    `json:"index"`
	Size      int64  `json:"size"`
	Digest    string `json:"digest"`
	Stamp     string `json:"stamp"`
}

// PartKey 是 (session,index) 的稳定字符串表示，供索引去重使用。
func PartKey(p Part) string {
	return p.SessionID + "#" + itoa(p.Index)
}

// itoa 是一个不依赖 strconv 的极小整数串化，避免在纯类型包里引入多余依赖。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
