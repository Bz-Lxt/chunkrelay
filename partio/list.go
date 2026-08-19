package partio

import (
	"os"
	"sort"
	"strconv"
	"strings"
)

// Indices 列出某会话已落盘分片的序号，按升序返回；目录不存在返回 nil。
func Indices(dir, sessionID string) ([]int, error) {
	sd := SessionDir(dir, sessionID)
	ents, err := os.ReadDir(sd)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]int, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		idx, ok := parseIndex(e.Name())
		if !ok {
			continue
		}
		out = append(out, idx)
	}
	sort.Ints(out)
	return out, nil
}

// ReadAll 按序号升序读回某会话全部分片正文。
func ReadAll(dir, sessionID string) ([][]byte, error) {
	idxs, err := Indices(dir, sessionID)
	if err != nil {
		return nil, err
	}
	out := make([][]byte, 0, len(idxs))
	for _, idx := range idxs {
		body, err := Read(dir, sessionID, idx)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		out = append(out, body)
	}
	return out, nil
}

// Count 返回某会话已落盘分片个数。
func Count(dir, sessionID string) (int, error) {
	idxs, err := Indices(dir, sessionID)
	if err != nil {
		return 0, err
	}
	return len(idxs), nil
}

// Contiguous 报告序号是否构成从 0 开始的连续区间。
func Contiguous(idxs []int) bool {
	for i, v := range idxs {
		if v != i {
			return false
		}
	}
	return true
}

// FirstGap 返回第一个缺失序号；若 0..n-1 全齐则返回 n。
func FirstGap(idxs []int) int {
	for i, v := range idxs {
		if v != i {
			return i
		}
	}
	return len(idxs)
}

func parseIndex(name string) (int, bool) {
	if !strings.HasSuffix(name, ".part") {
		return 0, false
	}
	stem := strings.TrimSuffix(name, ".part")
	n, err := strconv.Atoi(stem)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}
