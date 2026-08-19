package metric

import "sync"

// Event 是一条运维可见的活动记录，用于在运维页展示最近动作。
type Event struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Note string `json:"note,omitempty"`
}

// Journal 是一个固定容量的环形活动日志，线程安全。
type Journal struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
}

// NewJournal 构造一个容量为 cap 的活动日志，cap 偏小则取 64。
func NewJournal(cap int) *Journal {
	if cap < 4 {
		cap = 64
	}
	return &Journal{cap: cap, buf: make([]Event, 0, cap)}
}

// Publish 追加一条事件，缓冲未满时直接 append，否则覆盖最旧条目。
func (b *Journal) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List 返回按时间顺序的最近事件副本。
func (b *Journal) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[b.head:]...)
	out = append(out, b.buf[:b.head]...)
	return out
}

// Len 返回已记录事件数。
func (b *Journal) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}
