package httpapi

import (
	"net/http"

	"github.com/Bz-Lxt/chunkrelay/types"
)

// statusOf 把领域错误映射到 HTTP 状态码。
func statusOf(err error) int {
	switch err {
	case types.ErrInvalid, types.ErrDigest:
		return http.StatusBadRequest
	case types.ErrNotFound:
		return http.StatusNotFound
	case types.ErrIncomplete, types.ErrSize, types.ErrConflict, types.ErrQuota:
		return http.StatusConflict
	case types.ErrCanceled:
		return 499
	default:
		return http.StatusInternalServerError
	}
}

// errText 返回错误的可读文本，nil 时为 ok。
func errText(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
