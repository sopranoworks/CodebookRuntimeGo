package codebook_runtime

import "encoding/binary"

func int16ToBytesLE(v int16) []byte {
	return binary.LittleEndian.AppendUint16(nil, uint16(v))
}

func int32ToBytesLE(v int32) []byte {
	return binary.LittleEndian.AppendUint32(nil, uint32(v))
}

func int64ToBytesLE(v int64) []byte {
	return binary.LittleEndian.AppendUint64(nil, uint64(v))
}

func bytesToInt16LE(b []byte) int16 {
	return int16(binary.LittleEndian.Uint16(b))
}

func bytesToInt32LE(b []byte) int32 {
	return int32(binary.LittleEndian.Uint32(b))
}

func bytesToInt64LE(b []byte) int64 {
	return int64(binary.LittleEndian.Uint64(b))
}

func int16ToBytesBE(v int16) []byte {
	return binary.BigEndian.AppendUint16(nil, uint16(v))
}

func int32ToBytesBE(v int32) []byte {
	return binary.BigEndian.AppendUint32(nil, uint32(v))
}

func int64ToBytesBE(v int64) []byte {
	return binary.BigEndian.AppendUint64(nil, uint64(v))
}

func bytesToIn16BE(b []byte) int16 {
	return int16(binary.BigEndian.Uint16(b))
}

func bytesToIn32BE(b []byte) int32 {
	return int32(binary.BigEndian.Uint32(b))
}

func bytesToIn64BE(b []byte) int64 {
	return int64(binary.BigEndian.Uint64(b))
}

type Bool bool

func (b Bool) ToBytes() []byte {
	if b {
		return []byte{1}
	}
	return []byte{0}
}

type ByteArray []byte

func (bytes ByteArray) ToBytes() []byte {
	return bytes
}

type LE[T any] struct {
	Value T
}

func (le LE[T]) ToBytes() []byte {
	v := le.Value

	switch i := any(v).(type) {
	case int16:
		return int16ToBytesLE(i)
	case int32:
		return int32ToBytesLE(i)
	case int64:
		return int64ToBytesLE(i)
	default:
		return nil
	}
}

type BE[T any] struct {
	Value T
}

func (be BE[T]) ToBytes() []byte {
	v := be.Value
	switch i := any(v).(type) {
	case int16:
		return int16ToBytesBE(i)
	case int32:
		return int32ToBytesBE(i)
	case int64:
		return int64ToBytesBE(i)
	default:
		return nil
	}
}
