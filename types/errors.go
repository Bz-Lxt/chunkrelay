package types

import "errors"

// 公开错误。调用方据此区分失败原因，HTTP 层也据此选择状态码。
var (
	// ErrNotFound 表示按 id/digest 取不到记录。
	ErrNotFound = errors.New("not found")
	// ErrInvalid 表示入参不合法，例如 name 为空或 size 非正。
	ErrInvalid = errors.New("invalid")
	// ErrIncomplete 表示 Complete 时分片有缺口（序号不连续或总量不足）。
	ErrIncomplete = errors.New("incomplete parts")
	// ErrSize 表示拼合后的字节总数与会话声明的 size 不一致。
	ErrSize = errors.New("size mismatch")
	// ErrConflict 表示会话状态不允许该动作，例如对已完成的会话再 Complete。
	ErrConflict = errors.New("conflict")
	// ErrCanceled 表示上下文已取消，写路径未落盘即返回。
	ErrCanceled = errors.New("canceled")
	// ErrQuota 表示并发活跃会话数超过限额。
	ErrQuota = errors.New("quota")
	// ErrDigest 表示分片或对象摘要校验未通过。
	ErrDigest = errors.New("digest mismatch")
)

// IsCanceled 在错误由上下文取消引起时为真。
func IsCanceled(err error) bool { return errors.Is(err, ErrCanceled) }

// ClientError 区分调用方错误（4xx 语义）与服务端错误。
func ClientError(err error) bool {
	switch err {
	case ErrInvalid, ErrIncomplete, ErrSize, ErrConflict, ErrNotFound, ErrQuota, ErrDigest:
		return true
	default:
		return false
	}
}
