package codebook_runtime

type Response struct {
	Request
	ResultStatus int16
}

func (r *Response) ToBytes() []byte {
	return append(r.Request.ToBytes(), int16ToBytesLE(r.ResultStatus)...)
}