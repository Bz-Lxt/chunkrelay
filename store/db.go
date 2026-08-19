package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/chunkrelay/clock"

	_ "modernc.org/sqlite"
)

// DB 是 SQLite 持久化句柄，封装连接与 schema 初始化。
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open 在 path 处创建或打开 SQLite 库，设置单写连接与 WAL，并建表。
// clk 用于在 Touch 等便捷方法里取北京时间，nil 时回落默认。
func Open(path string, clk clock.Clock) (*DB, error) {
	clk = clock.Resolve(clk)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// SQLite 写入需要串行化，单连接避免 “database is locked”。
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(pragmaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close 关闭连接，重复调用安全。
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL 返回底层 *sql.DB，供需要直接执行查询的上层使用。
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock 返回库所用的时钟。
func (db *DB) Clock() clock.Clock { return db.clock }

// Path 返回库文件路径，供运维与诊断使用。
func (db *DB) Path() string { return db.path }

// SetMeta 写入或覆盖一条 meta 键值。
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta 读取一条 meta 值，不存在返回空串且无错。
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

// Ping 暴露连接健康检查给 HTTP /health。
func (db *DB) Ping(ctx context.Context) error {
	var one int
	return db.sql.QueryRowContext(ctx, `SELECT 1`).Scan(&one)
}
