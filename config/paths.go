package config

import "path/filepath"

// SQLitePath 返回目录下的 SQLite 主库文件路径。
func SQLitePath(dir string) string { return filepath.Join(dir, "relay.sqlite") }

// WALPath 返回目录下的应用层预写日志文件路径。
func WALPath(dir string) string { return filepath.Join(dir, "journal.wal") }

// PartsDir 返回目录下的分片文件根目录。
func PartsDir(dir string) string { return filepath.Join(dir, "parts") }

// ObjectsDir 返回目录下的拼合对象存储目录。
func ObjectsDir(dir string) string { return filepath.Join(dir, "objects") }

// SessionPartsDir 返回某会话的分片文件目录。
func SessionPartsDir(dir, sessionID string) string {
	return filepath.Join(PartsDir(dir), sessionID)
}
