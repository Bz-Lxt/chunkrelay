package clock

import "time"

// Name 返回业务时区的标准名，供日志与运维页展示。
func Name() string { return "Asia/Shanghai" }

// Zone 返回 GMT+8 的固定时区对象，避免依赖系统 zoneinfo 数据库。
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// OffsetSeconds 返回偏移秒数，便于序列化与校验。
func OffsetSeconds() int { return int(Offset / time.Second) }
