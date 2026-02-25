package codebook_runtime

// Ensure Response implements DecodedResponse at compile time.
var _ DecodedResponse = (*Response)(nil)

type Response struct {
	Request
	ResultStatus int16
}

func (r *Response) GetResultStatus() int16 { return r.ResultStatus }

func (r *Response) ToBytes() []byte {
	return append(r.Request.ToBytes(), int16ToBytesLE(r.ResultStatus)...)
}
