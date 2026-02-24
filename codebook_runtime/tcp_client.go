package codebook_runtime

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
)

// ResponseEvent groups a decoded response with its command ID and any error.
type ResponseEvent struct {
	CmdId    int16
	Response ByteEncodable
	Err      error
}

// TcpClient is a TCP client that supports optional TLS.
// It sends ByteEncodable messages as Packets and reads responses
// utilizing an injected Decoder. It supports both synchronous (ReadResponse)
// and asynchronous (StartReadLoop) reading.
type TcpClient struct {
	host      string
	port      int
	useTls    bool
	cipher    PacketCipher
	decoder   Decoder
	conn      net.Conn
	TlsConfig *tls.Config

	readChan chan ResponseEvent
	quitChan chan struct{}
}

// NewTcpClient creates a new TcpClient.
// If useTls is true, the connection will be established using TLS.
// cipher is used for packet-level encryption/decryption.
// decoder is used to decode response packets.
func NewTcpClient(host string, port int, useTls bool, cipher PacketCipher, decoder Decoder) *TcpClient {
	if cipher == nil {
		cipher = &DummyPacketCipher{}
	}
	return &TcpClient{
		host:     host,
		port:     port,
		useTls:   useTls,
		cipher:   cipher,
		decoder:  decoder,
		readChan: make(chan ResponseEvent, 100),
		quitChan: make(chan struct{}),
	}
}

// Connect establishes the TCP (or TLS) connection to the server.
func (c *TcpClient) Connect() error {
	addr := fmt.Sprintf("%s:%d", c.host, c.port)

	if c.useTls {
		tlsConfig := c.TlsConfig
		if tlsConfig == nil {
			tlsConfig = &tls.Config{}
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("TLS dial failed: %w", err)
		}
		c.conn = conn
	} else {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return fmt.Errorf("TCP dial failed: %w", err)
		}
		c.conn = conn
	}
	return nil
}

// Close closes the underlying connection and stops any running read loop.
func (c *TcpClient) Close() error {
	c.StopReadLoop()
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Send serializes a ByteEncodable (e.g. a codebook-generated request struct),
// wraps it in a Packet (optionally encrypted via the cipher), and writes
// the packet bytes to the connection.
func (c *TcpClient) Send(encodable ByteEncodable) error {
	if c.conn == nil {
		return errors.New("not connected")
	}

	data := encodable.ToBytes()

	var packet *Packet
	if c.cipher != nil {
		encrypted, err := c.cipher.Encrypt(data)
		if err != nil {
			return fmt.Errorf("encrypt failed: %w", err)
		}
		packet = NewEncryptedPacket(encrypted)
	} else {
		packet = NewPacket(data)
	}

	_, err := c.conn.Write(packet.ToBytes())
	if err != nil {
		return fmt.Errorf("write failed: %w", err)
	}
	return nil
}

// ReadResponse reads a Packet from the connection, decodes it via the cipher,
// and uses the Decoder to parse the response.
// Returns the command ID and the decoded ByteEncodable message.
func (c *TcpClient) ReadResponse() (int16, ByteEncodable, error) {
	if c.conn == nil {
		return 0, nil, errors.New("not connected")
	}
	if c.decoder == nil {
		return 0, nil, errors.New("no decoder configured")
	}

	packet, err := c.readPacket()
	if err != nil {
		return 0, nil, fmt.Errorf("read packet failed: %w", err)
	}

	decoded, err := packet.Decode(c.cipher)
	if err != nil {
		return 0, nil, fmt.Errorf("decode packet failed: %w", err)
	}

	reader := NewBytesReader(decoded.body)
	cmdId, resp, err := c.decoder.DecodeResponse(reader)
	if err != nil {
		return 0, nil, fmt.Errorf("decode response failed: %w", err)
	}

	return cmdId, resp, nil
}

// StartReadLoop starts a background goroutine that continuously reads packets
// from the connection and pushes them to a channel.
// Returns a read-only channel of ResponseEvents.
func (c *TcpClient) StartReadLoop() <-chan ResponseEvent {
	// Ensure we only have one loop running
	c.StopReadLoop()

	// Create channels if they were closed or don't exist
	if c.readChan == nil {
		c.readChan = make(chan ResponseEvent, 100)
	}
	c.quitChan = make(chan struct{})

	go func() {
		for {
			select {
			case <-c.quitChan:
				return
			default:
				cmdId, resp, err := c.ReadResponse()
				if err != nil {
					// We might be closing, don't block forever if channels are misaligned
					select {
					case c.readChan <- ResponseEvent{Err: err}:
					case <-c.quitChan:
					}
					// If the connection is closed/eof, stop the loop
					if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
						return
					}
				} else {
					select {
					case c.readChan <- ResponseEvent{CmdId: cmdId, Response: resp}:
					case <-c.quitChan:
					}
				}
			}
		}
	}()

	return c.readChan
}

// StopReadLoop stops the background read goroutine if it is running.
func (c *TcpClient) StopReadLoop() {
	if c.quitChan != nil {
		select {
		case <-c.quitChan:
			// Already closed
		default:
			close(c.quitChan)
		}
	}
}

// readPacket reads a single packet from the connection.
// Wire format: [VLong length] [body bytes] [int16 CRC]
// A negative length indicates the body is encrypted.
func (c *TcpClient) readPacket() (*Packet, error) {
	// Read the VLong length prefix byte-by-byte
	lengthBytes := make([]byte, 0, 10)
	for {
		var b [1]byte
		_, err := io.ReadFull(c.conn, b[:])
		if err != nil {
			return nil, fmt.Errorf("read length byte failed: %w", err)
		}
		lengthBytes = append(lengthBytes, b[0])
		// VLong termination: MSB set or 10 bytes read
		if b[0]&0x80 != 0 || len(lengthBytes) == 10 {
			break
		}
	}

	// Decode the VLong from the collected bytes
	vReader := NewBytesReader(lengthBytes)
	vl, err := vReader.DecodeVLong()
	if err != nil {
		return nil, fmt.Errorf("decode length failed: %w", err)
	}

	length := int64(vl)
	encrypted := length < 0
	if encrypted {
		length = -length
	}

	// Read the body
	body := make([]byte, length)
	_, err = io.ReadFull(c.conn, body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	// Read the CRC (int16, 2 bytes, little-endian)
	crcBytes := make([]byte, 2)
	_, err = io.ReadFull(c.conn, crcBytes)
	if err != nil {
		return nil, fmt.Errorf("read crc failed: %w", err)
	}
	wireCrc := bytesToInt16LE(crcBytes)

	// Verify CRC
	expectedCrc := calcCrc32(body)
	if wireCrc != expectedCrc {
		return nil, fmt.Errorf("CRC mismatch: got %d, expected %d", wireCrc, expectedCrc)
	}

	if encrypted {
		return NewEncryptedPacket(body), nil
	}
	return NewPacket(body), nil
}
