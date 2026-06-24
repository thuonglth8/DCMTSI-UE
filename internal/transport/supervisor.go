// Package transport là Transport Supervisor (Nhóm 2 — điều phối 3 pha):
//   pha 1 DTLS (Spike 1) -> pha 2 SCTP (Spike 2) -> pha 3 mở+phân loại stream (Spike 3).
package transport

import (
	"context"
	"fmt"

	"dcmtsi-ue/internal/core"
	"dcmtsi-ue/internal/transport/dtls"
	"dcmtsi-ue/internal/transport/sctp"
	"dcmtsi-ue/internal/transport/streams"
)

type Supervisor struct {
	connector *dtls.Connector
	sctp      *sctp.Manager
	registry  *streams.Registry
}

func NewSupervisor() (*Supervisor, error) {
	c, err := dtls.NewConnector()
	if err != nil {
		return nil, err
	}
	return &Supervisor{connector: c, registry: streams.New()}, nil
}

// LocalFingerprint -> cấp cho Nhóm 1 để đưa vào SDP offer.
func (s *Supervisor) LocalFingerprint() string { return s.connector.Fingerprint() }

// Registry -> để Nhóm 3/4 (và demo) truy cập stream theo loại.
func (s *Supervisor) Registry() *streams.Registry { return s.registry }

// Establish chạy 3 pha dựa trên descriptor đã chốt ở Nhóm 1.
func (s *Supervisor) Establish(ctx context.Context, d core.DCSessionDescriptor) error {
	// ---- PHA 1: DTLS (Spike 1) ----
	if d.LocalRole != core.RoleActive {
		return fmt.Errorf("pha 1: hiện chỉ hỗ trợ UE vai active")
	}
	secure, err := s.connector.Dial(ctx, d.RemoteAddr, d.RemoteFingerprint)
	if err != nil {
		return fmt.Errorf("pha 1 DTLS thất bại: %w", err)
	}

	// ---- PHA 2: SCTP association trên nền DTLS (Spike 2) ----
	mgr, err := sctp.NewClient(secure)
	if err != nil {
		return fmt.Errorf("pha 2 SCTP thất bại: %w", err)
	}
	s.sctp = mgr

	// ---- PHA 3: mở + phân loại + gắn handle từng stream (Spike 3) ----
	for _, ch := range d.Channels {
		s.registry.Register(ch.StreamID, ch.SubProtocol) // tự phân loại BDC/ADC
		st, err := mgr.OpenStream(ch.StreamID)
		if err != nil {
			return fmt.Errorf("pha 3 mở stream %d: %w", ch.StreamID, err)
		}
		s.registry.Attach(ch.StreamID, st)
	}
	return nil
}

func (s *Supervisor) Close() error {
	if s.sctp != nil {
		return s.sctp.Close()
	}
	return nil
}