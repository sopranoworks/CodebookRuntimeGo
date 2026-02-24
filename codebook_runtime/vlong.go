package codebook_runtime

import "errors"

type VLong int64

func NewVLong(v int64) VLong {
	return VLong(v)
}

func (v VLong) ToBytes() []byte {
	flag := v < 0
	if flag {
		v = VLong(uint64(v) ^ 0xffffffffffffffff)
	}
	tmp := make([]byte, 10)
	var f uint8 = 0x00
	if flag {
		f = 0x40
	}
	tmp[0] = uint8(v&0x3f) | f
	tmp[1] = uint8((v >> 6) & 0x7f)
	tmp[2] = uint8((v >> 13) & 0x7f)
	tmp[3] = uint8((v >> 20) & 0x7f)
	tmp[4] = uint8((v >> 27) & 0x7f)
	tmp[5] = uint8((v >> 34) & 0x7f)
	tmp[6] = uint8((v >> 41) & 0x7f)
	tmp[7] = uint8((v >> 48) & 0x7f)
	tmp[8] = uint8((v >> 55) & 0x7f)
	tmp[9] = uint8((v >> 62) & 0x01)

	var i = 9
	for tmp[i] == 0 && i > 0 {
		i--
	}
	tmp[i] |= 0x80
	return tmp[:i+1]
}

// Length returns the number of bytes this VLong takes when encoded
func (v VLong) Length() int {
	return len(v.ToBytes())
}

func (reader *BytesReader) DecodeVLong() (VLong, error) {
	tmp := make([]byte, 10)
	var i = 0
	for {
		if reader.Len() == 0 {
			return 0, errors.New("read VLong error")
		}
		b, err := reader.ReadByte()
		if err != nil {
			return 0, err
		}
		tmp[i] = b
		i++
		if tmp[i-1]&0x80 != 0 || i == 10 {
			break
		}
	}

	i = i - 1
	flag := tmp[0]&0x40 == 0x40

	var r int64
	if i == 0 {
		r = int64(tmp[0] & 0x3f)
	} else {
		r = int64(tmp[i] & 0x7f)
		i--
		for ; i > 0; i-- {
			r = r << 7
			r = r | int64(tmp[i]&0x7f)
		}
		r = (r << 6) | int64(tmp[0]&0x3f)
	}
	if flag {
		r = int64(uint64(r) ^ 0xffffffffffffffff)
	}
	return VLong(r), nil
}
