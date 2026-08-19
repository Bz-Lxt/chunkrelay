package engine

import (
	"context"
	"os"

	"github.com/Bz-Lxt/chunkrelay/metric"
	"github.com/Bz-Lxt/chunkrelay/partio"
	"github.com/Bz-Lxt/chunkrelay/types"
)

// Get 按内容寻址摘要读取拼合后的对象，返回元数据与正文。
// 对象不存在时返回 types.ErrNotFound。
func (r *Relay) Get(ctx context.Context, digestStr string) (types.Object, []byte, error) {
	if err := ctx.Err(); err != nil {
		return types.Object{}, nil, types.ErrCanceled
	}
	if digestStr == "" {
		return types.Object{}, nil, types.ErrInvalid
	}
	r.mu.Lock()
	obj, err := r.db.GetObject(ctx, digestStr)
	r.mu.Unlock()
	if err != nil {
		return obj, nil, err
	}
	body, err := partio.ReadObject(r.objects, digestStr)
	if err != nil {
		if os.IsNotExist(err) {
			return obj, nil, types.ErrNotFound
		}
		return obj, nil, err
	}
	return obj, body, nil
}

// ListSessions 按状态过滤会话，status 为空返回全部。
func (r *Relay) ListSessions(ctx context.Context, status string) ([]types.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.ListSessions(ctx, status)
}

// GetSession 按 id 返回会话状态，供调用方与测试观测。
func (r *Relay) GetSession(ctx context.Context, id string) (types.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.GetSession(ctx, id)
}

// ListParts 返回某会话已登记的分片索引记录。
func (r *Relay) ListParts(ctx context.Context, sessionID string) ([]types.Part, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.ListParts(ctx, sessionID)
}

// ListObjects 按创建时间倒序返回对象索引记录，limit<=0 取最近 50 条。
func (r *Relay) ListObjects(ctx context.Context, limit int) ([]types.Object, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.ListObjects(ctx, limit)
}

// Stats 返回运维计数快照。
func (r *Relay) Stats() map[string]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.metric.Snapshot()
	active := r.active
	out["active"] = int64(active)
	return out
}

// Events 返回最近活动记录副本。
func (r *Relay) Events() []metric.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.events.List()
}
