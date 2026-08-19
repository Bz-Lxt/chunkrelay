package types

// 会话状态常量。
const (
	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusAborted   = "aborted"
)

// KnownStatus 报告 s 是否落在已定义状态集合内，用于校验输入与持久化值。
func KnownStatus(s string) bool {
	switch s {
	case StatusActive, StatusCompleted, StatusAborted:
		return true
	default:
		return false
	}
}

// TerminalStatus 报告 s 是否表示会话已结束。
func TerminalStatus(s string) bool {
	return s == StatusCompleted || s == StatusAborted
}

// ActiveStatus 报告 s 是否表示会话仍在收片。
func ActiveStatus(s string) bool { return s == StatusActive }
