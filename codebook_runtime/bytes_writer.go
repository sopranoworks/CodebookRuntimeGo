package codebook_runtime

import (
	"encoding/binary"
	"math"
)

type ByteEncodable interface {
	ToBytes() []byte
}

type BytesWriter struct {
	Bytes []byte
}

func NewBytesWriter() *BytesWriter {
	return &BytesWriter{}
}

func (w *BytesWriter) WriteInt16LE(v int16) *BytesWriter {
	w.Bytes = binary.LittleEndian.AppendUint16(w.Bytes, uint16(v))
	return w
}

func (w *BytesWriter) WriteInt32LE(v int32) *BytesWriter {
	w.Bytes = binary.LittleEndian.AppendUint32(w.Bytes, uint32(v))
	return w
}

func (w *BytesWriter) WriteInt64LE(v int64) *BytesWriter {
	w.Bytes = binary.LittleEndian.AppendUint64(w.Bytes, uint64(v))
	return w
}

func (w *BytesWriter) WriteString(s string) *BytesWriter {
	w.Bytes = append(w.Bytes, []byte(s)...)
	return w
}

func (w *BytesWriter) WriteInt16BE(v int16) *BytesWriter {
	w.Bytes = binary.BigEndian.AppendUint16(w.Bytes, uint16(v))
	return w
}

func (w *BytesWriter) WriteInt32BE(v int32) *BytesWriter {
	w.Bytes = binary.BigEndian.AppendUint32(w.Bytes, uint32(v))
	return w
}

func (w *BytesWriter) WriteInt64BE(v int64) *BytesWriter {
	w.Bytes = binary.BigEndian.AppendUint64(w.Bytes, uint64(v))
	return w
}

func (w *BytesWriter) WriteFloat32LE(v float32) *BytesWriter {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, math.Float32bits(v))
	w.Bytes = append(w.Bytes, buf...)
	return w
}

func (w *BytesWriter) WriteFloat64LE(v float64) *BytesWriter {
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, math.Float64bits(v))
	w.Bytes = append(w.Bytes, buf...)
	return w
}

func (w *BytesWriter) WriteFloat32BE(v float32) *BytesWriter {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, math.Float32bits(v))
	w.Bytes = append(w.Bytes, buf...)
	return w
}

func (w *BytesWriter) WriteFloat64BE(v float64) *BytesWriter {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, math.Float64bits(v))
	w.Bytes = append(w.Bytes, buf...)
	return w
}

func (w *BytesWriter) WriteByte(b byte) *BytesWriter {
	w.Bytes = append(w.Bytes, b)
	return w
}

func (w *BytesWriter) WriteBytes(b []byte) *BytesWriter {
	w.Bytes = append(w.Bytes, b...)
	return w
}

func (w *BytesWriter) WriteBool(b bool) *BytesWriter {
	if b {
		w.WriteByte(1)
	} else {
		w.WriteByte(0)
	}
	return w
}

//func (w *BytesWriter) WriteVLong(v VLong) *BytesWriter {
//	w.WriteBytes(v.ToBytes())
//	return w
//}

func (w *BytesWriter) Write(encodable ByteEncodable) *BytesWriter {
	w.WriteBytes(encodable.ToBytes())
	return w
}

//func (w *BytesWriter) WriteStringN(s *StringN) *BytesWriter {
//	w.WriteBytes(s.ToBytes())
//	return w
//}
//
//func (w *BytesWriter) WriteRequest(request *Request) *BytesWriter {
//	w.WriteVLong(VLong(request.Timestamp))
//	w.WriteInt16LE(request.CmdId)
//	return w
//}
