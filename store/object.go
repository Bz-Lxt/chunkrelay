package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/chunkrelay/types"
)

// PutPart 插入或覆盖一条分片索引记录。
func (db *DB) PutPart(ctx context.Context, p types.Part) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO parts(session_id,idx,size,digest,stamp)
		VALUES(?,?,?,?,?)
		ON CONFLICT(session_id,idx) DO UPDATE SET
			size=excluded.size, digest=excluded.digest, stamp=excluded.stamp`,
		p.SessionID, p.Index, p.Size, p.Digest, p.Stamp)
	return err
}

// GetPart 取单条分片索引记录，不存在返回 ErrNotFound。
func (db *DB) GetPart(ctx context.Context, sessionID string, index int) (types.Part, error) {
	var p types.Part
	err := db.sql.QueryRowContext(ctx, `SELECT session_id,idx,size,digest,stamp
		FROM parts WHERE session_id=? AND idx=?`, sessionID, index).Scan(
		&p.SessionID, &p.Index, &p.Size, &p.Digest, &p.Stamp)
	if err == sql.ErrNoRows {
		return p, types.ErrNotFound
	}
	return p, err
}

// ListParts 按 idx 升序返回某会话的全部分片索引记录。
func (db *DB) ListParts(ctx context.Context, sessionID string) ([]types.Part, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT session_id,idx,size,digest,stamp
		FROM parts WHERE session_id=? ORDER BY idx`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Part
	for rows.Next() {
		var p types.Part
		if err := rows.Scan(&p.SessionID, &p.Index, &p.Size, &p.Digest, &p.Stamp); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CountParts 返回某会话已登记分片数。
func (db *DB) CountParts(ctx context.Context, sessionID string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM parts WHERE session_id=?`, sessionID).Scan(&n)
	return n, err
}

// DeleteParts 删除某会话的全部分片索引记录。
func (db *DB) DeleteParts(ctx context.Context, sessionID string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM parts WHERE session_id=?`, sessionID)
	return err
}

// PutObject 插入或覆盖一条对象索引记录。
func (db *DB) PutObject(ctx context.Context, o types.Object) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO objects(digest,size,origin,created)
		VALUES(?,?,?,?)
		ON CONFLICT(digest) DO UPDATE SET
			size=excluded.size, origin=excluded.origin, created=excluded.created`,
		o.Digest, o.Size, o.Origin, o.Created)
	return err
}

// GetObject 按 digest 取对象索引记录，不存在返回 ErrNotFound。
func (db *DB) GetObject(ctx context.Context, digest string) (types.Object, error) {
	var o types.Object
	err := db.sql.QueryRowContext(ctx, `SELECT digest,size,origin,created
		FROM objects WHERE digest=?`, digest).Scan(
		&o.Digest, &o.Size, &o.Origin, &o.Created)
	if err == sql.ErrNoRows {
		return o, types.ErrNotFound
	}
	return o, err
}

// ListObjects 按创建时间倒序返回对象索引记录，limit<=0 取最近 50 条。
func (db *DB) ListObjects(ctx context.Context, limit int) ([]types.Object, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT digest,size,origin,created
		FROM objects ORDER BY created DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Object
	for rows.Next() {
		var o types.Object
		if err := rows.Scan(&o.Digest, &o.Size, &o.Origin, &o.Created); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// CountObjects 返回对象总数。
func (db *DB) CountObjects(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM objects`).Scan(&n)
	return n, err
}
