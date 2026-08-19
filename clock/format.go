package clock

import "time"

// Format 把时间格式化为北京时间下的“年-月-日 时:分:秒”字符串，零值返回空串。
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format("2006-01-02 15:04:05")
}

// Parse 是 Format 的逆运算，空串返回零值且无错。
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, Zone())
}

// Since 计算从 t 到 now 的经过时长，任一为零则返回 0。
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds 给 t 加上 sec 秒，sec 为 0 则原样返回。
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Before reports whether t1 is strictly before t2, treating zero as the
// earliest possible moment so empty timestamps sort first.
func Before(t1, t2 time.Time) bool {
	if t1.IsZero() {
		return !t2.IsZero()
	}
	if t2.IsZero() {
		return false
	}
	return t1.Before(t2)
}
