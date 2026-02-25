package codebook_runtime

// Ensure Request implements DecodedRequest at compile time.
var _ DecodedRequest = (*Request)(nil)

type Request struct {
	Timestamp int64
	CmdId     int16
}

func (r *Request) GetTimestamp() int64 { return r.Timestamp }
func (r *Request) GetCmdId() int16     { return r.CmdId }

func (r *Request) ToBytes() []byte {
	buf := VLong(r.Timestamp).ToBytes()
	buf = append(buf, int16ToBytesLE(r.CmdId)...)
	return buf
}
