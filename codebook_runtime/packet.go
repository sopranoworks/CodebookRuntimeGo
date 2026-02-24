package codebook_runtime

type Packet struct {
	encrypted bool
	body      []byte
	crc32     int16
}

func calcCrc32(buf []byte) int16 {
	var c = 0

	for _, b := range buf {
		c = c + int(b)
	}
	return int16(c ^ 0xFFFF)
}

func NewEncryptedPacket(bytes []byte) *Packet {
	return &Packet{
		encrypted: true,
		body:      bytes,
		crc32:     calcCrc32(bytes),
	}
}

func NewPacket(bytes []byte) *Packet {
	return &Packet{
		encrypted: false,
		body:      bytes,
		crc32:     calcCrc32(bytes),
	}
}

func (p *Packet) Decode(cipher PacketCipher) (*Packet, error) {
	if p.encrypted {
		bytes, err := cipher.Decrypt(p.body)
		if err != nil {
			return nil, err
		}
		return NewPacket(bytes), nil
	}
	return p, nil
}

func (p *Packet) Length() int {
	return len(p.body)
}

func (p *Packet) ToBytes() []byte {
	var l = p.Length()
	if p.encrypted {
		l = -l
	}
	bytes := append(NewVLong(int64(l)).ToBytes(), p.body...)
	return append(bytes, int16ToBytesLE(p.crc32)...)
}
