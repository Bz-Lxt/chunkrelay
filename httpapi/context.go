package httpapi

import (
	"net/http"
	"strconv"
	"strings"
)

// queryDefault 取查询参数，为空时返回 fallback。
func queryDefault(r *http.Request, key, fallback string) string {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	return v
}

// queryInt 取查询参数为整数，缺失或非法时返回 fallback。
func queryInt(r *http.Request, key string, fallback int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// methodOf 返回请求方法，便于日志统一。
func methodOf(r *http.Request) string { return r.Method }
