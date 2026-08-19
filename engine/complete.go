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

// completeBody 是预写日志 OpComplete 记录承载的结构。
type completeBody struct {
	SessionID string `json:"session_id"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
	Origin    string `json:"origin"`
}

// Complete 校验分片齐全后拼合并计算摘要，落盘对象并标记会话完成。
// 缺片（序号不连续）或拼合后字节总数与声明 size 不符时返回对应错误。
func (r *Relay) Complete(ctx context.Context, id string) (types.Object, error) {
	if err := ctx.Err(); err != nil {
		return types.Object{}, types.ErrCanceled
	}
	if id == "" {
		return types.Object{}, types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.db.GetSession(ctx, id)
	if err != nil {
		return types.Object{}, err
	}
	if s.Status == types.StatusCompleted {
		// 已完成：幂等返回既有对象。
		return r.db.GetObject(ctx, s.Digest)
	}
	if s.Status == types.StatusAborted {
		return types.Object{}, types.ErrConflict
	}
	// 从磁盘按序号读回分片正文，序号必须构成从 0 起的连续区间，否则判缺片。
	idxs, err := partio.Indices(r.parts, id)
	if err != nil {
		return types.Object{}, err
	}
	if !partio.Contiguous(idxs) || len(idxs) == 0 {
		return types.Object{}, types.ErrIncomplete
	}
	chunks, err := partio.ReadAll(r.parts, id)
	if err != nil {
		return types.Object{}, err
	}
	// 再按索引记录复核每个分片摘要，任何不一致即拒绝。
	parts, err := r.db.ListParts(ctx, id)
	if err != nil {
		return types.Object{}, err
	}
	if !verifyParts(chunks, parts) {
		return types.Object{}, types.ErrDigest
	}
	var total int64
	for _, c := range chunks {
		total += int64(len(c))
	}
	if total != s.Size {
		return types.Object{}, types.ErrSize
	}
	obj := types.Object{
		Digest:  digest.Sum(concatBytes(chunks)),
		Size:    total,
		Origin:  s.Name,
		Created: clock.Format(r.clock.Now()),
	}
	// 落盘对象正文（原子写 + fsync），再登记索引。
	if err := partio.WriteObject(r.objects, obj.Digest, concatBytes(chunks)); err != nil {
		return obj, err
	}
	if err := r.db.PutObject(ctx, obj); err != nil {
		return obj, err
	}
	// 预写日志记录完成，随后更新会话状态。
	cbody, _ := json.Marshal(completeBody{
		SessionID: id, Digest: obj.Digest, Size: obj.Size, Origin: obj.Origin,
	})
	if err := r.wal.Append(wal.Record{Op: wal.OpComplete, Body: cbody, Stamp: obj.Created}); err != nil {
		return obj, err
	}
	s.Status = types.StatusCompleted
	s.Digest = obj.Digest
	s.Updated = obj.Created
	if err := r.db.PutSession(ctx, s); err != nil {
		return obj, err
	}
	r.active--
	r.hot.Delete(id)
	r.metric.Add("completed", 1)
	r.events.Publish(metric.Event{Kind: "complete", ID: id, Note: obj.Digest})
	return obj, nil
}

// Abort 丢弃未完成会话：删除磁盘分片、清理索引、并把放弃动作写入预写日志，
// 以便重启重放时同样能把会话清掉。对已完成会话调用返回冲突错误。
func (r *Relay) Abort(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	if id == "" {
		return types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.db.GetSession(ctx, id)
	if err != nil {
		return err
	}
	if s.Status == types.StatusAborted {
		return nil
	}
	if s.Status == types.StatusCompleted {
		return types.ErrConflict
	}
	now := clock.Format(r.clock.Now())
	abody, _ := json.Marshal(map[string]string{"session_id": id})
	if err := r.wal.Append(wal.Record{Op: wal.OpAbort, Body: abody, Stamp: now}); err != nil {
		return err
	}
	// 先删磁盘分片，再清索引；即使索引清理失败，磁盘分片已被清掉。
	if err := partio.RemoveSession(r.parts, id); err != nil {
		return err
	}
	if err := r.db.DeleteSession(ctx, id); err != nil {
		return err
	}
	if r.active > 0 {
		r.active--
	}
	r.hot.Delete(id)
	r.metric.Add("aborted", 1)
	r.events.Publish(metric.Event{Kind: "abort", ID: id})
	return nil
}

// verifyParts 校验磁盘读回的分片摘要与索引记录逐一一致。
func verifyParts(chunks [][]byte, parts []types.Part) bool {
	if len(chunks) != len(parts) {
		return false
	}
	for i, p := range parts {
		if p.Index != i {
			return false
		}
		if digest.Sum(chunks[i]) != p.Digest {
			return false
		}
	}
	return true
}

// concatBytes 把分片按序拼回完整字节串。
func concatBytes(parts [][]byte) []byte {
	var n int
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}
