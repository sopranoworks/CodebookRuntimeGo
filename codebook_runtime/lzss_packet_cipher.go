package codebook_runtime

import (
	"encoding/binary"
	"errors"
	"io"
)

type LzssPacketCipher struct{}

func findMatch(bytes []byte, p int, dic int, limit int) (bool, int, int) {
	if dic == 0 {
		return false, 0, 1
	}

	maxLen := 0
	maxLenPos := 0
	hit := false
	d := bytes[p]

	for i := 1; i <= dic; i++ {
		if bytes[p-i] == d {
			t := 1
			for t < 15+3 && p+t < limit && bytes[p-i+t] == bytes[p+t] {
				t++
			}
			if t >= 3 && maxLen < t {
				maxLen = t
				maxLenPos = i
				hit = true
			}
		}
	}

	if hit {
		return true, maxLenPos, maxLen
	}
	return false, 0, 1
}

func (c *LzssPacketCipher) Encrypt(bytes []byte) ([]byte, error) {
	var body []byte
	limit := len(bytes)
	l := limit
	p := 0
	dic := 0

	for l > 0 {
		var flag byte = 0
		var chunk []byte

		j := 0

		for j < 8 && l > 0 {
			hit, pos, length := findMatch(bytes, p, dic, limit)
			if hit {
				flag |= 1 << uint(j)
				code := (((pos - 1) & 0xfff) << 4) | ((length - 3) & 0x0f)
				codeBytes := make([]byte, 2)
				binary.LittleEndian.PutUint16(codeBytes, uint16(code))
				chunk = append(chunk, codeBytes...)
			} else {
				chunk = append(chunk, bytes[p])
			}

			consumed := 1
			if hit {
				consumed = length
			}
			p += consumed

			dic += consumed
			if dic > 4096 {
				dic = 4096
			}
			l -= consumed
			j++
		}

		body = append(body, flag)
		body = append(body, chunk...)

		if len(body) >= limit {
			l = 0 // break compression
		}
	}

	if len(body) < limit {
		res := append(NewVLong(int64(limit)).ToBytes(), body...)
		if len(res) < limit {
			return res, nil
		}
	}

	return nil, errors.New("compression not effective")
}

func (c *LzssPacketCipher) Decrypt(bytes []byte) ([]byte, error) {
	reader := NewBytesReader(bytes)
	limitVLong, err := reader.DecodeVLong()
	if err != nil {
		return nil, err
	}

	limit := int(limitVLong)
	length := 0

	buffer := make([]byte, limit)
	codeBytes := make([]byte, 2)

	for length < limit {
		flagByte, err := reader.ReadByte()
		if err != nil {
			return nil, err
		}
		flag := int(flagByte) & 0xff

		i := 0
		for i < 8 && length < limit {
			if (flag & (1 << uint(i))) != 0 {
				_, err := io.ReadFull(reader, codeBytes)
				if err != nil {
					return nil, err
				}

				code := int(binary.LittleEndian.Uint16(codeBytes))
				pos := ((code >> 4) & 0x0fff) + 1
				sz := (code & 0x0f) + 3

				for j := 0; j < sz; j++ {
					if length-pos+(j%pos) < 0 || length+j >= limit {
						return nil, errors.New("decoding exceeded buffer bounds")
					}
					b := buffer[length-pos+(j%pos)]
					buffer[length+j] = b
				}
				length += sz
			} else {
				b, err := reader.ReadByte()
				if err != nil {
					return nil, err
				}
				if length >= limit {
					return nil, errors.New("decoding exceeded buffer bounds")
				}
				buffer[length] = b
				length++
			}
			i++
		}
	}

	return buffer, nil
}
