package partio

import (
	"fmt"
	"os"
	"path/filepath"
)

// Write 把分片正文写入 dir/sessionID/index.part，先写临时文件再原子改名并 fsync，
// 保证崩溃后要么完整存在要么不存在，不留半提交记录。
func Write(dir, sessionID string, index int, body []byte) error {
	if err := os.MkdirAll(SessionDir(dir, sessionID), 0o755); err != nil {
		return err
	}
	final := PartPath(dir, sessionID, index)
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	if err := syncFile(tmp); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return syncDir(filepath.Dir(final))
}

// Read 读取指定分片正文，文件不存在时返回的错误可被 os.IsNotExist 识别。
func Read(dir, sessionID string, index int) ([]byte, error) {
	return os.ReadFile(PartPath(dir, sessionID, index))
}

// Remove 删除单个分片文件，文件不存在不视为错误。
func Remove(dir, sessionID string, index int) error {
	err := os.Remove(PartPath(dir, sessionID, index))
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}

// RemoveSession 删除某会话的全部分片及其目录，目录不存在不视为错误。
func RemoveSession(dir, sessionID string) error {
	sd := SessionDir(dir, sessionID)
	if err := os.RemoveAll(sd); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return nil
}

// Exists 报告指定分片文件是否存在。
func Exists(dir, sessionID string, index int) bool {
	_, err := os.Stat(PartPath(dir, sessionID, index))
	return err == nil
}

// Size 返回分片文件字节数。
func Size(dir, sessionID string, index int) (int64, error) {
	fi, err := os.Stat(PartPath(dir, sessionID, index))
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

func syncFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	if err := d.Sync(); err != nil {
		_ = d.Close()
		return err
	}
	return d.Close()
}

// SessionDir 返回某会话的分片目录绝对路径片段。
func SessionDir(dir, sessionID string) string {
	return filepath.Join(dir, sessionID)
}

// PartPath 返回单片分片文件路径。
func PartPath(dir, sessionID string, index int) string {
	return filepath.Join(SessionDir(dir, sessionID), fmt.Sprintf("%010d.part", index))
}
