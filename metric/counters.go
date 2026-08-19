package metric

import "sync"

// Counters 是线程安全的命名计数器集合，供运维统计使用。
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New 构造一个空计数器集合。
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add 给名为 name 的计数器加上 n。
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Get 返回名为 name 的计数器当前值，不存在则返回 0。
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Snapshot 返回当前所有计数器的副本，调用方可安全持有与遍历。
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Reset 清空所有计数器，主要用于测试。
func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}
