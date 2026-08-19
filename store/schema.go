package store

// schemaSQL 建库时执行，全部使用 IF NOT EXISTS 以保证可重入。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions(
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	size INTEGER NOT NULL,
	status TEXT NOT NULL,
	digest TEXT NOT NULL DEFAULT '',
	received INTEGER NOT NULL DEFAULT 0,
	parts INTEGER NOT NULL DEFAULT 0,
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS parts(
	session_id TEXT NOT NULL,
	idx INTEGER NOT NULL,
	size INTEGER NOT NULL,
	digest TEXT NOT NULL,
	stamp TEXT NOT NULL,
	PRIMARY KEY(session_id, idx)
);
CREATE TABLE IF NOT EXISTS objects(
	digest TEXT PRIMARY KEY,
	size INTEGER NOT NULL,
	origin TEXT NOT NULL DEFAULT '',
	created TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_parts_session ON parts(session_id);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);
`

// pragmaSQL 在每次连接上执行，开启 SQLite 原生 WAL 与较宽松的同步策略，
// 使数据库层自身也具备崩溃可恢复能力。
const pragmaSQL = `
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
PRAGMA foreign_keys=ON;
PRAGMA busy_timeout=5000;
`
