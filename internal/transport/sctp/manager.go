// SCTP Manager .
// Dựng SCTP ASSOCIATION trên nền net.Conn đã mã hóa (output của DTLS ),
// mở/nhận stream

package sctp

import (
	"net"

	"github.com/pion/logging"
	psctp "github.com/pion/sctp" 
)

type Manager struct {
	assoc *psctp.Association
}

func newManager(secure net.Conn, isClient bool) (*Manager, error) {
	cfg := psctp.Config{
		NetConn:              secure, // <-- kết nối DTLS 
		MaxReceiveBufferSize: 1024 * 1024,
		LoggerFactory:        logging.NewDefaultLoggerFactory(),
	}
	var (
		a   *psctp.Association
		err error
	)
	if isClient {
		a, err = psctp.Client(cfg) // UE: gửi INIT 
	} else {
		a, err = psctp.Server(cfg) // MF: chờ INIT
	}
	if err != nil {
		return nil, err
	}
	return &Manager{assoc: a}, nil // chỉ trả về SAU khi 4-way handshake xong
}

// NewClient — phía UE (DTLS active -> SCTP client). Block tới khi association established.
func NewClient(secure net.Conn) (*Manager, error) { return newManager(secure, true) }

// NewServer — phía MF (chờ INIT). 
func NewServer(secure net.Conn) (*Manager, error) { return newManager(secure, false) }

// OpenStream mở một stream theo id với PPID Binary (53).
func (m *Manager) OpenStream(id uint16) (*psctp.Stream, error) {
	return m.assoc.OpenStream(id, psctp.PayloadTypeWebRTCBinary)
}

// AcceptStream chờ một stream mới do đối phương khởi tạo (phía MF dùng).
func (m *Manager) AcceptStream() (*psctp.Stream, error) {
	return m.assoc.AcceptStream()
}

func (m *Manager) Close() error { return m.assoc.Close() }