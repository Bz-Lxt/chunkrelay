package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic 是预写日志帧的魔数，用于重放时快速判别损坏帧。
const Magic uint32 = 0x43524c59

// Op 是写操作的种类常量。
const (
	OpStart    = "start"
	OpPart     = "part"
	OpComplete = "complete"
	OpAbort    = "abort"
)

// Record 是一条预写日志记录，Body 为操作结构体的 JSON 编码。
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode 把记录编码成带魔数与长度前缀的帧，便于按帧重放。
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	return buf, nil
}

// Decode 是 Encode 的逆运算，校验魔数与长度后还原记录。
func Decode(frame []byte) (Record, error) {
	if len(frame) < 8 {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-8 {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[8:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// FrameSize 返回帧的总长度（含 8 字节头），用于按帧推进读取游标。
func FrameSize(payloadLen int) int { return 8 + payloadLen }
