package wal

import "encoding/json"

// DumpJSON 把一列记录序列化为 JSON，供运维页或诊断导出使用。
func DumpJSON(recs []Record) ([]byte, error) {
	return json.MarshalIndent(recs, "", "  ")
}

// CountByOp 按操作种类统计记录条数，用于运维页展示。
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// Intact 报告序号是否单调不减，用于判断日志是否被截断或乱序。
func Intact(recs []Record) bool {
	var prev uint64
	for _, rec := range recs {
		if rec.Seq < prev {
			return false
		}
		prev = rec.Seq
	}
	return true
}

// Len 返回记录条数。
func Len(recs []Record) int { return len(recs) }
