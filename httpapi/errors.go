package httpapi

import (
	"github.com/Bz-Lxt/chunkrelay/types"
)

// statusOf 把领域错误映射到 HTTP 状态码。
// ErrCanceled 是传输层独有语义（499，客户端在响应前断开），单独处理；
// 其余领域错误复用 types.StatusCode 的统一映射，避免各接入点各写一份而漏分支。
func statusOf(err error) int {
	switch err {
	case types.ErrCanceled:
		return 499
	default:
		return types.StatusCode(err)
	}
}

// errText 返回错误的可读文本，nil 时为 ok。
func errText(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
