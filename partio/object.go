package partio

import (
	"os"
	"path/filepath"
)

// ObjectPath 返回对象正文在内容寻址存储下的路径。
func ObjectPath(objectsDir, digest string) string {
	return filepath.Join(objectsDir, digest)
}

// WriteObject 把拼合后的对象正文原子写入 objects/ 下以摘要命名的文件。
func WriteObject(objectsDir, digest string, body []byte) error {
	if err := os.MkdirAll(objectsDir, 0o755); err != nil {
		return err
	}
	final := ObjectPath(objectsDir, digest)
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
	return syncDir(objectsDir)
}

// ReadObject 读取对象正文，文件不存在时返回可被 os.IsNotExist 识别的错误。
func ReadObject(objectsDir, digest string) ([]byte, error) {
	return os.ReadFile(ObjectPath(objectsDir, digest))
}

// ObjectExists 报告对象正文是否已落盘。
func ObjectExists(objectsDir, digest string) bool {
	_, err := os.Stat(ObjectPath(objectsDir, digest))
	return err == nil
}

// RemoveObject 删除对象正文，不存在不视为错误。
func RemoveObject(objectsDir, digest string) error {
	err := os.Remove(ObjectPath(objectsDir, digest))
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}
