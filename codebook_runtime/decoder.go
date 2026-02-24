package codebook_runtime

// Decoder is an interface for decoding protocol requests and responses.
// Codebook generates protocol decoders that match these signatures.
type Decoder interface {
	DecodeRequest(reader *BytesReader) (int16, ByteEncodable, error)
	DecodeResponse(reader *BytesReader) (int16, ByteEncodable, error)
}
