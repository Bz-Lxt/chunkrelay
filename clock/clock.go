package clock

import (
	"sync"
	"time"
)

// Offset 是北京时间相对 UTC 的固定偏移，GMT+8。
const Offset = 8 * time.Hour

// Clock 是可注入的时钟抽象，所有业务时间都经它获取，便于测试冻结时间。
type Clock interface {
	// Now 返回当前时间，实现应落在 Asia/Shanghai 时区。
	Now() time.Time
}

// Beijing 是默认实现，返回北京时间并截断到秒。
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed 返回一个恒定时间，用于确定性测试。
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T.In(Zone()) }

// Step 每次调用都前进一步，产出严格递增的时间序列，便于重现有序事件。
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep 构造一个从 start 开始、每次推进 step 的步进时钟；step 非正则取 1 秒。
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start.In(Zone()), step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Resolve 把任意 Clock 折回非空实现，nil 时回落到北京时间。
func Resolve(c Clock) Clock {
	if c == nil {
		return Beijing{}
	}
	return c
}
