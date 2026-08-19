package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/chunkrelay/clock"
	"github.com/Bz-Lxt/chunkrelay/digest"
	"github.com/Bz-Lxt/chunkrelay/idgen"
	"github.com/Bz-Lxt/chunkrelay/metric"
	"github.com/Bz-Lxt/chunkrelay/partio"
	"github.com/Bz-Lxt/chunkrelay/types"
	"github.com/Bz-Lxt/chunkrelay/wal"
)

// progress 是某会话在内存中维护的已收字节镜像，供快速状态查询，免去每次读库。
type progress struct {
	received int64
}

// Start 开启一次上传会话，登记到 SQLite 与预写日志后返回会话状态。
// 上下文已取消时立即返回且不落盘，错误可被 types.IsCanceled 识别。
func (r *Relay) Start(ctx context.Context, name string, size int64) (types.Session, error) {
	if err := ctx.Err(); err != nil {
		return types.Session{}, types.ErrCanceled
	}
	name = clipName(name)
	if name == "" {
		return types.Session{}, types.ErrInvalid
	}
	if size <= 0 {
		return types.Session{}, types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active >= MaxActive {
		return types.Session{}, types.ErrQuota
	}
	now := clock.Format(r.clock.Now())
	s := types.Session{
		ID:      idgen.Next("sess", r.clock),
		Name:    name,
		Size:    size,
		Status:  types.StatusActive,
		Created: now,
		Updated: now,
	}
	body, _ := json.Marshal(s)
	if err := r.wal.Append(wal.Record{Op: wal.OpStart, Body: body, Stamp: now}); err != nil {
		return s, err
	}
	if err := r.db.PutSession(ctx, s); err != nil {
		return s, err
	}
	r.active++
	r.hot.Store(s.ID, &progress{})
	r.metric.Add("started", 1)
	r.events.Publish(metric.Event{Kind: "start", ID: s.ID, Note: s.Name})
	return s, nil
}

// Part 写入一片：正文落盘到 parts/，元数据登记到 SQLite 与预写日志。
// 对已结束会话写片返回冲突错误；上下文已取消时立即返回且不留半提交记录。
func (r *Relay) Part(ctx context.Context, id string, index int, body []byte) (types.Part, error) {
	if err := ctx.Err(); err != nil {
		return types.Part{}, types.ErrCanceled
	}
	if id == "" {
		return types.Part{}, types.ErrInvalid
	}
	if index < 0 {
		return types.Part{}, types.ErrInvalid
	}
	// 先取出会话当前累计字节数的快照，待落盘后再据此前推内存进度。
	hp, hok := r.hot.Load(id)
	var snap int64
	if hok {
		snap = hp.(*progress).received
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.db.GetSession(ctx, id)
	if err != nil {
		return types.Part{}, err
	}
	if types.IsTerminal(s) {
		return types.Part{}, types.ErrConflict
	}
	if int64(len(body)) > s.Size {
		return types.Part{}, types.ErrSize
	}
	now := clock.Format(r.clock.Now())
	p := types.Part{
		SessionID: id,
		Index:     index,
		Size:      int64(len(body)),
		Digest:    digest.Sum(body),
		Stamp:     now,
	}
	// 先落盘分片正文（临时文件 + 原子改名 + fsync），保证崩溃后要么完整存在要么不存在。
	if err := partio.Write(r.parts, id, index, body); err != nil {
		return p, err
	}
	wbody, _ := json.Marshal(p)
	if err := r.wal.Append(wal.Record{Op: wal.OpPart, Body: wbody, Stamp: now}); err != nil {
		return p, err
	}
	if err := r.db.PutPart(ctx, p); err != nil {
		return p, err
	}
	s.Received += int64(len(body))
	s.Parts++
	s.Updated = now
	if err := r.db.PutSession(ctx, s); err != nil {
		return p, err
	}
	// 用进入临界区前的快照前推内存进度，并发写片各自只看到自己的增量。
	if hok {
		hp.(*progress).received = snap + int64(len(body))
	}
	r.metric.Add("parted", 1)
	r.metric.Add("bytes", int64(len(body)))
	r.events.Publish(metric.Event{Kind: "part", ID: id, Note: clock.Format(r.clock.Now())})
	return p, nil
}

// Progress 返回某会话内存镜像中的累计已收字节数，用于快速状态查询。
// 会话不存在或已结束（镜像被回收）时 ok 为假。
func (r *Relay) Progress(ctx context.Context, id string) (int64, bool) {
	if err := ctx.Err(); err != nil {
		return 0, false
	}
	if id == "" {
		return 0, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.hot.Load(id)
	if !ok {
		return 0, false
	}
	return v.(*progress).received, true
}

func clipName(s string) string {
	s = trimSpace(s)
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
