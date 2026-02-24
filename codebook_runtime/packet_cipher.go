package codebook_runtime

type PacketCipher interface {
	Encrypt(bytes []byte) ([]byte, error)
	Decrypt(bytes []byte) ([]byte, error)
}

type DummyPacketCipher struct{}

func (d *DummyPacketCipher) Encrypt(bytes []byte) ([]byte, error) {
	return bytes, nil
}

func (d *DummyPacketCipher) Decrypt(bytes []byte) ([]byte, error) {
	return bytes, nil
}
