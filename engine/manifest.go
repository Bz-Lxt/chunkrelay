package engine

import (
	"context"

	"github.com/Bz-Lxt/chunkrelay/types"
)

// Manifest 返回某次会话的汇总视图：会话状态、已登记分片索引，
// 以及会话已完成时拼合后的内容寻址对象。未完成会话不附带对象。
// 会话不存在返回 ErrNotFound；上下文已取消时不落盘即返回。
func (r *Relay) Manifest(ctx context.Context, id string) (types.Manifest, error) {
	if err := ctx.Err(); err != nil {
		return types.Manifest{}, types.ErrCanceled
	}
	if id == "" {
		return types.Manifest{}, types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.db.GetSession(ctx, id)
	if err != nil {
		return types.Manifest{}, err
	}
	m := types.Manifest{Session: s}
	parts, err := r.db.ListParts(ctx, id)
	if err != nil {
		return m, err
	}
	m.Parts = parts
	if s.Status == types.StatusCompleted {
		obj, err := r.db.GetObject(ctx, s.Digest)
		if err != nil {
			return m, err
		}
		m.Object = &obj
	}
	// 把对象摘要提到根层，便于调用方不进 object 嵌套直接取用。
	m.ObjectDigest = m.Object.Digest
	return m, nil
}
