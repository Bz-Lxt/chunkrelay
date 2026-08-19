package httpapi

import "net/http"

// fallbackHTML 在嵌入资源为空时兜底返回的最简运维页，保证 / 永远有内容。
const fallbackHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>chunkrelay</title>
<style>body{font-family:ui-sans-serif,system-ui;margin:32px;background:#0f172a;color:#e2e8f0}
h1{font-size:22px}a{color:#7dd3fc}</style></head>
<body><h1>chunkrelay 运维页</h1><p><a href="/health">health</a> · <a href="/v1/uploads">uploads</a></p></body></html>`

// serveFallback 写入兜底运维页。
func serveFallback(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(fallbackHTML))
}
