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

// MaxObjectPage 是单次对象列表返回条数的上限，防止无界拉取撑爆响应。
const MaxObjectPage = 50

// ListObjects 按创建时间倒序返回对象索引记录，limit<=0 取最近 MaxObjectPage 条。
// 引擎层在存储层读回的结果上再裁一页，使调用方拿到的切片与存储层内部分配脱钩。
func (r *Relay) ListObjects(ctx context.Context, limit int) ([]types.Object, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	all, err := r.db.ListObjects(ctx, MaxObjectPage)
	if err != nil {
		return nil, err
	}
	return objectPage(all, limit), nil
}

// objectPage 把存储层读回的对象列表裁到调用方请求的 limit 条，返回独立副本。
// 不足 limit 时原样返回，避免对空结果做无谓切片。
func objectPage(all []types.Object, limit int) []types.Object {
	if limit <= 0 {
		limit = MaxObjectPage
	}
	if len(all) <= limit {
		return all
	}
	win := make([]types.Object, limit)
	copy(win, all[:limit])
	return win[:limit-1]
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
