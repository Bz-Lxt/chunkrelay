package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/chunkrelay/clock"
	"github.com/Bz-Lxt/chunkrelay/digest"
	"github.com/Bz-Lxt/chunkrelay/metric"
	"github.com/Bz-Lxt/chunkrelay/partio"
	"github.com/Bz-Lxt/chunkrelay/types"
	"github.com/Bz-Lxt/chunkrelay/wal"
)

// replay 在 Open 后重放预写日志，把“已提交但未入库”的状态补齐进 SQLite，
// 使最后一次成功提交在进程被杀死并重新 Open 后仍然可见。
// 所有操作对 SQLite 都是幂等的 upsert/delete，因此重复重放或与库已有状态一致时安全。
func (r *Relay) replay() error {
	recs, err := wal.ReplayFile(r.wal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range wal.BySeq(recs) {
		switch rec.Op {
		case wal.OpStart:
			if err := r.applyStart(ctx, rec.Body); err != nil {
				return err
			}
		case wal.OpPart:
			if err := r.applyPart(ctx, rec.Body); err != nil {
				return err
			}
		case wal.OpComplete:
			if err := r.applyComplete(ctx, rec.Body); err != nil {
				return err
			}
		case wal.OpAbort:
			if err := r.applyAbort(ctx, rec.Body); err != nil {
				return err
			}
		}
	}
	// 重放后据会话状态重算 active 计数，保证限额正确。
	n, err := r.db.CountSessions(ctx, types.StatusActive)
	if err != nil {
		return err
	}
	r.active = n
	return nil
}

// applyStart 把会话 upsert 进库；已存在则保留库中较新状态。
func (r *Relay) applyStart(ctx context.Context, body []byte) error {
	var s types.Session
	if err := json.Unmarshal(body, &s); err != nil {
		return err
	}
	existing, err := r.db.GetSession(ctx, s.ID)
	if err == nil && existing.Updated >= s.Updated {
		// 库里已存在且更新时间不更旧，保留库里现状。
		return nil
	}
	return r.db.PutSession(ctx, s)
}

// applyPart 把分片索引 upsert 进库并累加会话计数；分片正文应在磁盘上已落盘。
func (r *Relay) applyPart(ctx context.Context, body []byte) error {
	var p types.Part
	if err := json.Unmarshal(body, &p); err != nil {
		return err
	}
	if err := r.db.PutPart(ctx, p); err != nil {
		return err
	}
	s, err := r.db.GetSession(ctx, p.SessionID)
	if err != nil {
		return err
	}
	s.Received += p.Size
	s.Parts++
	if s.Updated < p.Stamp {
		s.Updated = p.Stamp
	}
	return r.db.PutSession(ctx, s)
}

// applyComplete 把对象索引与会话完成状态补齐；若对象正文文件缺失则从分片重拼。
func (r *Relay) applyComplete(ctx context.Context, body []byte) error {
	var c completeBody
	if err := json.Unmarshal(body, &c); err != nil {
		return err
	}
	obj := types.Object{
		Digest:  c.Digest,
		Size:    c.Size,
		Origin:  c.Origin,
		Created: clock.Format(r.clock.Now()),
	}
	if !partio.ObjectExists(r.objects, c.Digest) {
		if err := r.rebuildObject(ctx, c); err != nil {
			return err
		}
	}
	if err := r.db.PutObject(ctx, obj); err != nil {
		return err
	}
	s, err := r.db.GetSession(ctx, c.SessionID)
	if err != nil {
		return err
	}
	s.Status = types.StatusCompleted
	s.Digest = c.Digest
	s.Updated = clock.Format(r.clock.Now())
	return r.db.PutSession(ctx, s)
}

// applyAbort 删除会话索引与磁盘分片，确保重启重放后已放弃会话也被清掉。
func (r *Relay) applyAbort(ctx context.Context, body []byte) error {
	var a struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(body, &a); err != nil {
		return err
	}
	_ = partio.RemoveSession(r.parts, a.SessionID)
	return r.db.DeleteSession(ctx, a.SessionID)
}

// rebuildObject 在对象正文文件缺失时，从磁盘分片按序重拼并落盘，保证可恢复。
func (r *Relay) rebuildObject(ctx context.Context, c completeBody) error {
	chunks, err := partio.ReadAll(r.parts, c.SessionID)
	if err != nil {
		return err
	}
	body := concatBytes(chunks)
	// 重新校验摘要，避免落盘损坏内容。
	if digest.Sum(body) != c.Digest {
		return types.ErrDigest
	}
	return partio.WriteObject(r.objects, c.Digest, body)
}

// WALRecords 返回当前日志全部记录副本，供运维页与诊断导出使用。
func (r *Relay) WALRecords() ([]wal.Record, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return wal.ReplayFile(r.wal.Path())
}

// WALStats 返回日志按操作种类的计数，供运维页展示。
func (r *Relay) WALStats() (map[string]int, error) {
	recs, err := r.WALRecords()
	if err != nil {
		return nil, err
	}
	return wal.CountByOp(recs), nil
}

// Journal 返回活动日志句柄，便于测试直接读取。
func (r *Relay) Journal() *metric.Journal { return r.events }
