package wal

// FilterOp 从一列记录中筛出指定操作种类。
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq 返回记录中的最大序号，空列返回 0。
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// BySeq 按序号升序返回记录副本，用于按提交顺序重放。
func BySeq(recs []Record) []Record {
	out := make([]Record, len(recs))
	copy(out, recs)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1].Seq > out[j].Seq; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}

// IndexOf 返回第一条匹配操作种类记录的位置，不存在返回 -1。
func IndexOf(recs []Record, op string) int {
	for i, rec := range recs {
		if rec.Op == op {
			return i
		}
	}
	return -1
}
