// Package core chứa boundary objects dùng chung giữa các tầng.
package core

// DTLSRole — vai trò DTLS, suy từ a=setup trong SDP (Nhóm 1).
type DTLSRole int

const (
	RoleActive  DTLSRole = iota // gửi ClientHello (UE)
	RolePassive                 // chờ (MF)
)

func (r DTLSRole) String() string {
	if r == RoleActive {
		return "active"
	}
	return "passive"
}

// DataChannelDesc — một data channel khai báo trong SDP (a=dcmap).
type DataChannelDesc struct {
	StreamID    uint16
	SubProtocol string // "http" cho Bootstrap DC
	Ordered     bool
}

// DCSessionDescriptor — HỢP ĐỒNG Nhóm 1 -> Nhóm 2. Nhóm 2 chỉ đọc, KHÔNG parse SDP.
type DCSessionDescriptor struct {
	RemoteAddr        string // "IP:port" của MF
	RemoteFingerprint string // a=fingerprint của MF
	LocalRole         DTLSRole
	SCTPPort          int
	MaxMessageSize    int
	Channels          []DataChannelDesc
}