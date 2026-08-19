package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/chunkrelay/types"
)

// PutSession 插入或覆盖一条会话，冲突时更新可变字段。
func (db *DB) PutSession(ctx context.Context, s types.Session) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO sessions(
		id,name,size,status,digest,received,parts,created,updated)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, size=excluded.size, status=excluded.status,
			digest=excluded.digest, received=excluded.received, parts=excluded.parts,
			updated=excluded.updated`,
		s.ID, s.Name, s.Size, s.Status, s.Digest, s.Received, s.Parts, s.Created, s.Updated)
	return err
}

// GetSession 按 id 取会话，不存在返回 ErrNotFound。
func (db *DB) GetSession(ctx context.Context, id string) (types.Session, error) {
	var s types.Session
	err := db.sql.QueryRowContext(ctx, `SELECT id,name,size,status,digest,received,parts,created,updated
		FROM sessions WHERE id=?`, id).Scan(
		&s.ID, &s.Name, &s.Size, &s.Status, &s.Digest, &s.Received, &s.Parts, &s.Created, &s.Updated)
	if err == sql.ErrNoRows {
		return s, types.ErrNotFound
	}
	return s, err
}

// ListSessions 按 status 过滤并按创建时间倒序返回；status 为空返回全部。
func (db *DB) ListSessions(ctx context.Context, status string) ([]types.Session, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if status == "" {
		rows, err = db.sql.QueryContext(ctx, `SELECT id,name,size,status,digest,received,parts,created,updated
			FROM sessions ORDER BY created DESC`)
	} else {
		rows, err = db.sql.QueryContext(ctx, `SELECT id,name,size,status,digest,received,parts,created,updated
			FROM sessions WHERE status=? ORDER BY created DESC`, status)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Session
	for rows.Next() {
		var s types.Session
		if err := rows.Scan(&s.ID, &s.Name, &s.Size, &s.Status, &s.Digest, &s.Received, &s.Parts, &s.Created, &s.Updated); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// DeleteSession 删除会话及其分片索引记录。
func (db *DB) DeleteSession(ctx context.Context, id string) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM parts WHERE session_id=?`, id); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE id=?`, id); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// CountSessions 返回指定状态的会话数，status 为空返回总数。
func (db *DB) CountSessions(ctx context.Context, status string) (int, error) {
	var n int
	var err error
	if status == "" {
		err = db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM sessions`).Scan(&n)
	} else {
		err = db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM sessions WHERE status=?`, status).Scan(&n)
	}
	return n, err
}
