package codebook_runtime

type Request struct {
	Timestamp int64
	CmdId     int16
}

func (r *Request) ToBytes() []byte {
	buf := VLong(r.Timestamp).ToBytes()
	buf = append(buf, int16ToBytesLE(r.CmdId)...)
	return buf
}
