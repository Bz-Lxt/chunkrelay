package types

// Manifest 汇总某次上传会话的可观察状态：会话本身、已登记分片索引，
// 以及（若会话已完成拼合）拼合后的内容寻址对象。未完成会话不附带对象，
// 其 Object 为 nil。
type Manifest struct {
	// Session 是被汇总会话的当前状态副本。
	Session Session `json:"session"`
	// Parts 是该会话已登记的分片索引记录，按序号升序。
	Parts []Part `json:"parts"`
	// Object 仅在会话已完成时非空，指向拼合后的内容寻址对象。
	Object *Object `json:"object"`
	// ObjectDigest 是拼合对象摘要的便捷回显，未完成会话为空串。
	ObjectDigest string `json:"object_digest,omitempty"`
}
