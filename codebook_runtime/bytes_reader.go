package codebook_runtime

import (
	"bytes"
	"encoding/binary"
	"math"
)

type BytesReader struct {
	bytes.Reader
}

func NewBytesReader(buf []byte) *BytesReader {
	return &BytesReader{Reader: *bytes.NewReader(buf)}
}

func (reader *BytesReader) ReadByte() (byte, error) {
	return reader.Reader.ReadByte()
}

func (reader *BytesReader) ReadBytes(length int) ([]byte, error) {
	buf := make([]byte, length)
	_, err := reader.Read(buf)
	return buf, err
}

func (reader *BytesReader) Seek(offset int64, whence int) (int64, error) {
	return reader.Reader.Seek(offset, whence)
}

func (reader *BytesReader) ReadBool() bool {
	b, _ := reader.ReadByte()
	if b == 1 {
		return true
	}
	return false
}

func (reader *BytesReader) DecodeInt16LE() (int16, error) {
	buf := make([]byte, 2)
	_, err := reader.Read(buf)
	if err != nil {
		return 0, err
	}
	return int16(binary.LittleEndian.Uint16(buf)), nil
}

func (reader *BytesReader) DecodeInt32LE() (int32, error) {
	buf := make([]byte, 4)
	_, err := reader.Read(buf)
	if err != nil {
		return 0, err
	}
	return int32(binary.LittleEndian.Uint32(buf)), nil
}

func (reader *BytesReader) DecodeInt64LE() (int64, error) {
	buf := make([]byte, 8)
	_, err := reader.Read(buf)
	if err != nil {
		return 0, err
	}
	return int64(binary.LittleEndian.Uint64(buf)), nil
}

func (reader *BytesReader) DecodeInt16BE() (int16, error) {
	buf := make([]byte, 2)
	_, err := reader.Read(buf)
	if err != nil {
		return 0, err
	}
	return int16(binary.BigEndian.Uint16(buf)), nil
}

func (reader *BytesReader) DecodeInt32BE() (int32, error) {
	buf := make([]byte, 4)
	_, err := reader.Read(buf)
	if err != nil {
		return 0, err
	}
	return int32(binary.BigEndian.Uint32(buf)), nil
}

func (reader *BytesReader) DecodeInt64BE() (int64, error) {
	buf := make([]byte, 8)
	_, err := reader.Read(buf)
	if err != nil {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(buf)), nil
}

func (reader *BytesReader) DecodeFloat32LE() (float32, error) {
	bits, err := reader.DecodeInt32LE()
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(uint32(bits)), nil
}

func (reader *BytesReader) DecodeFloat64LE() (float64, error) {
	bits, err := reader.DecodeInt64LE()
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(uint64(bits)), nil
}

func (reader *BytesReader) DecodeFloat32BE() (float32, error) {
	bits, err := reader.DecodeInt32BE()
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(uint32(bits)), nil
}

func (reader *BytesReader) DecodeFloat64BE() (float64, error) {
	bits, err := reader.DecodeInt64BE()
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(uint64(bits)), nil
}

func (reader *BytesReader) DecodeByteString() ([]byte, error) {
	length, err := reader.DecodeVLong()
	if err != nil {
		return nil, err
	}
	return reader.ReadBytes(int(length))
}

func (reader *BytesReader) DecodeStringDynamic() (string, error) {
	bytes, err := reader.DecodeByteString()
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
