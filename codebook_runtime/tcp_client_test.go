package codebook_runtime

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"sync"
	"testing"
	"time"
)

// testDecoder is a minimal Decoder implementation for tests.
type testDecoder struct{}

func (d *testDecoder) DecodeRequest(reader *BytesReader) (DecodedRequest, error) {
	timestamp, _ := reader.DecodeVLong()
	cmdId, err := reader.DecodeInt16LE()
	return &Request{Timestamp: int64(timestamp), CmdId: cmdId}, err
}

func (d *testDecoder) DecodeResponse(reader *BytesReader) (DecodedResponse, error) {
	timestamp, _ := reader.DecodeVLong()
	cmdId, err := reader.DecodeInt16LE()
	if err != nil {
		return nil, err
	}
	resultStatus, _ := reader.DecodeInt16LE()
	return &Response{
		Request:      Request{Timestamp: int64(timestamp), CmdId: cmdId},
		ResultStatus: resultStatus,
	}, nil
}

// echoHandler handles a single connection: reads one packet and writes it back.
func echoHandler(conn net.Conn, cipher PacketCipher) {
	defer conn.Close()

	// Read VLong length
	lengthBytes := make([]byte, 0, 10)
	for {
		var b [1]byte
		_, err := conn.Read(b[:])
		if err != nil {
			return
		}
		lengthBytes = append(lengthBytes, b[0])
		if b[0]&0x80 != 0 || len(lengthBytes) == 10 {
			break
		}
	}

	vReader := NewBytesReader(lengthBytes)
	vl, err := vReader.DecodeVLong()
	if err != nil {
		return
	}

	length := int64(vl)
	encrypted := length < 0
	if encrypted {
		length = -length
	}

	body := make([]byte, length)
	n := 0
	for n < int(length) {
		nn, err := conn.Read(body[n:])
		if err != nil {
			return
		}
		n += nn
	}

	// Read CRC
	crcBytes := make([]byte, 2)
	_, err = conn.Read(crcBytes)
	if err != nil {
		return
	}

	// Decrypt if needed, then echo back as-is
	var plainBody []byte
	if encrypted {
		plainBody, err = cipher.Decrypt(body)
		if err != nil {
			return
		}
	} else {
		plainBody = body
	}

	// Echo the plain body back as a response packet
	var responsePacket *Packet
	if encrypted {
		enc, err := cipher.Encrypt(plainBody)
		if err != nil {
			return
		}
		responsePacket = NewEncryptedPacket(enc)
	} else {
		responsePacket = NewPacket(plainBody)
	}

	conn.Write(responsePacket.ToBytes())
}

// startTestServer starts a TCP listener. Returns the listener and its port.
func startTestServer(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start test server: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	return ln, port
}

func TestTcpClientConnectClose(t *testing.T) {
	ln, port := startTestServer(t)
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		conn.Close()
	}()

	client := NewTcpClient("127.0.0.1", port, false, &DummyPacketCipher{}, &testDecoder{})

	err := client.Connect()
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	err = client.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestTcpClientSendAndReceive(t *testing.T) {
	cipher := &DummyPacketCipher{}
	ln, port := startTestServer(t)
	defer ln.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		echoHandler(conn, cipher)
	}()

	client := NewTcpClient("127.0.0.1", port, false, cipher, &testDecoder{})
	err := client.Connect()
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer client.Close()

	// Send a Request (which implements ByteEncodable)
	req := &Request{Timestamp: 1234567890, CmdId: 42}
	err = client.Send(req)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	// Read the echoed packet back and decode
	resp, err := client.ReadResponse()
	if err != nil {
		t.Fatalf("ReadResponse failed: %v", err)
	}

	if resp.GetCmdId() != 42 {
		t.Errorf("expected CmdId 42, got %d", resp.GetCmdId())
	}

	wg.Wait()
}

// generateSelfSignedCert creates a self-signed TLS certificate for testing.
func generateSelfSignedCert() (tls.Certificate, *x509.CertPool, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{Organization: []string{"Test"}},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}

	cert := tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  key,
	}

	pool := x509.NewCertPool()
	x509Cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	pool.AddCert(x509Cert)

	return cert, pool, nil
}

func TestTcpClientTLS(t *testing.T) {
	cert, certPool, err := generateSelfSignedCert()
	if err != nil {
		t.Fatalf("failed to generate cert: %v", err)
	}

	cipher := &DummyPacketCipher{}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", tlsConfig)
	if err != nil {
		t.Fatalf("failed to start TLS server: %v", err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		echoHandler(conn, cipher)
	}()

	client := NewTcpClient("127.0.0.1", port, true, cipher, &testDecoder{})
	client.TlsConfig = &tls.Config{
		RootCAs: certPool,
	}

	err = client.Connect()
	if err != nil {
		t.Fatalf("TLS Connect failed: %v", err)
	}
	defer client.Close()

	// Send a Response (which also implements ByteEncodable)
	resp := &Response{
		Request:      Request{Timestamp: 9876543210, CmdId: 99},
		ResultStatus: 0,
	}
	err = client.Send(resp)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	decoded, err := client.ReadResponse()
	if err != nil {
		t.Fatalf("ReadResponse failed: %v", err)
	}

	if decoded.GetCmdId() != 99 {
		t.Errorf("expected CmdId 99, got %d", decoded.GetCmdId())
	}

	wg.Wait()
}

func TestTcpClientAsyncRead(t *testing.T) {
	cipher := &DummyPacketCipher{}
	ln, port := startTestServer(t)
	defer ln.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		for i := 0; i < 3; i++ {
			// echoHandler closes the connection at the end!
			// We must NOT use echoHandler since it has a defer conn.Close()
			// Instead, let's copy its logic or just use a waiting loop

			// Let's implement an inline echo reading logic
			lengthBytes := make([]byte, 0, 10)
			for {
				var b [1]byte
				_, err := conn.Read(b[:])
				if err != nil {
					return
				}
				lengthBytes = append(lengthBytes, b[0])
				if b[0]&0x80 != 0 || len(lengthBytes) == 10 {
					break
				}
			}
			vReader := NewBytesReader(lengthBytes)
			vl, _ := vReader.DecodeVLong()
			length := int64(vl)
			encrypted := length < 0
			if encrypted {
				length = -length
			}
			body := make([]byte, length)
			conn.Read(body)

			crcBytes := make([]byte, 2)
			conn.Read(crcBytes)

			var plainBody []byte
			if encrypted {
				plainBody, _ = cipher.Decrypt(body)
			} else {
				plainBody = body
			}

			var responsePacket *Packet
			if encrypted {
				enc, _ := cipher.Encrypt(plainBody)
				responsePacket = NewEncryptedPacket(enc)
			} else {
				responsePacket = NewPacket(plainBody)
			}
			conn.Write(responsePacket.ToBytes())
		}
		conn.Close()
	}()

	client := NewTcpClient("127.0.0.1", port, false, cipher, &testDecoder{})
	err := client.Connect()
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer client.Close()

	ch := client.StartReadLoop()

	for i := 0; i < 3; i++ {
		req := &Request{Timestamp: int64(100 + i), CmdId: int16(42 + i)}
		err = client.Send(req)
		if err != nil {
			t.Fatalf("Send failed: %v", err)
		}
	}

	for i := 0; i < 3; i++ {
		select {
		case event := <-ch:
			if event.Err != nil {
				t.Fatalf("Async read error: %v", event.Err)
			}
			expectedCmdId := int16(42 + i)
			if event.Response.GetCmdId() != expectedCmdId {
				t.Errorf("expected CmdId %d, got %d", expectedCmdId, event.Response.GetCmdId())
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("Timeout waiting for async read %d", i)
		}
	}

	client.StopReadLoop()
	wg.Wait()
}
