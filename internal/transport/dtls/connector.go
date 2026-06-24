// Package dtls là DTLS Connector (Nhóm 2 — pha 1). Trả về net.Conn đã mã hóa cho SCTP.
package dtls

import (
	"context"
	"crypto/tls"
	"net"

	pion "github.com/pion/dtls/v2"
)

type Connector struct{ cert tls.Certificate }

func NewConnector() (*Connector, error) {
	cert, err := genCert()
	if err != nil {
		return nil, err
	}
	return &Connector{cert: cert}, nil
}

// Fingerprint -> để Nhóm 1 đưa vào a=fingerprint của SDP offer.
func (c *Connector) Fingerprint() string { return FingerprintSHA256(c.cert) }

func (c *Connector) clientConfig(expFp string) *pion.Config {
	return &pion.Config{
		Certificates:          []tls.Certificate{c.cert},
		InsecureSkipVerify:    true, // không CA -> verify bằng fingerprint
		VerifyPeerCertificate: makeVerifier("UE→MF", expFp),
	}
}
func (c *Connector) serverConfig(expFp string) *pion.Config {
	return &pion.Config{
		Certificates:          []tls.Certificate{c.cert},
		ClientAuth:            pion.RequireAnyClientCert, // mutual auth
		VerifyPeerCertificate: makeVerifier("MF→UE", expFp),
	}
}

// Dial — vai ACTIVE (UE): gửi ClientHello tới MF. Trả net.Conn đã mã hóa.
func (c *Connector) Dial(ctx context.Context, remoteAddr, expFp string) (net.Conn, error) {
	ra, err := net.ResolveUDPAddr("udp", remoteAddr)
	if err != nil {
		return nil, err
	}
	return pion.DialWithContext(ctx, "udp", ra, c.clientConfig(expFp))
}

// Listen — vai PASSIVE (mô phỏng MF).
func (c *Connector) Listen(localAddr, expFp string) (net.Listener, error) {
	la, err := net.ResolveUDPAddr("udp", localAddr)
	if err != nil {
		return nil, err
	}
	return pion.Listen("udp", la, c.serverConfig(expFp))
}