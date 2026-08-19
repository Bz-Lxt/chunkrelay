package config

import "strings"

// ValidDir 判断目录字符串是否合法：非空、非根、不含 NUL。
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr 判断监听地址是否形如 host:port 且不含空白。
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// ValidName 判断逻辑对象名是否可用：去空白后非空。
func ValidName(name string) bool {
	return strings.TrimSpace(name) != ""
}

// ValidSize 判断声明总大小是否为正。
func ValidSize(size int64) bool { return size > 0 }
