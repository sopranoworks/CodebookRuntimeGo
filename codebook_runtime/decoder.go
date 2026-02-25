package codebook_runtime

// DecodedRequest is the interface for decoded protocol request results.
// Generated request types implement this via getter methods.
type DecodedRequest interface {
	ByteEncodable
	GetTimestamp() int64
	GetCmdId() int16
}

// DecodedResponse is the interface for decoded protocol response results.
// Generated response types implement this via getter methods.
type DecodedResponse interface {
	DecodedRequest
	GetResultStatus() int16
}

// Decoder is an interface for decoding protocol requests and responses.
// Codebook generates protocol decoders that implement this interface.
// Each decoded Request implements DecodedRequest and each decoded
// Response implements DecodedResponse, providing access to common
// protocol fields such as Timestamp, CmdId, and ResultStatus.
type Decoder interface {
	DecodeRequest(reader *BytesReader) (DecodedRequest, error)
	DecodeResponse(reader *BytesReader) (DecodedResponse, error)
}
