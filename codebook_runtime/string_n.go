package codebook_runtime

import "errors"

type StringN struct {
	Value []rune
	Limit int
}

func (s *StringN) String() string {
	return string(s.Value)
}

func NewStringN(s string, n int) *StringN {
	runeS := []rune(s)
	return &StringN{Value: runeS[:min(len(runeS), n)], Limit: n}
}

func (s *StringN) ToBytes() []byte {
	str := s.String()
	buf := VLong(len(str)).ToBytes()
	buf = append(buf, []byte(str)...)
	return buf
}

func (reader *BytesReader) DecodeStringN(n int) (*StringN, error) {
	vlong, err := reader.DecodeVLong()
	if err != nil {
		return nil, err
	}

	if vlong < 0 {
		return nil, errors.New("negative string length")
	}

	if vlong == 0 {
		return &StringN{Value: []rune(""), Limit: n}, nil
	}
	bytes := make([]byte, vlong)
	_, err = reader.Read(bytes)
	if err != nil {
		return nil, err
	}
	return &StringN{Value: []rune(string(bytes[:min(VLong(n), vlong)])), Limit: n}, nil
}
