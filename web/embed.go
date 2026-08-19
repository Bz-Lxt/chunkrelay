package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html
var files []byte

// FS 返回嵌入的运维页静态资源文件系统。
func FS() fs.FS {
	return embed.FS{}
}

// Index 返回运维页 HTML 字节。
func Index() []byte { return files }

// ContentType 返回运维页的 Content-Type。
func ContentType() string { return "text/html; charset=utf-8" }
