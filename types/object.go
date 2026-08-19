package types

// Object 是拼合并校验通过后的内容寻址对象。
type Object struct {
	// Digest 是对象正文的 sha256 十六进制摘要，也是内容寻址键。
	Digest string `json:"digest"`
	// Size 是对象正文字节数，应等于对应会话声明的 Size。
	Size int64 `json:"size"`
	// Origin 是产生该对象的会话声明的逻辑对象名。
	Origin string `json:"origin"`
	// Created 是 Asia/Shanghai 时区下的人类可读时间戳。
	Created string `json:"created"`
}

// EqualObject 仅按摘要比较，摘要相同即视为同一对象。
func EqualObject(a, b Object) bool { return a.Digest == b.Digest && a.Digest != "" }

// ObjectKey 是对象在内容寻址存储下的稳定字符串键。
func ObjectKey(o Object) string { return o.Digest }
