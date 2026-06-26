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

func (s *Supervisor) LocalFingerprint() string { return s.connector.Fingerprint() }

func (s *Supervisor) Registry() *streams.Registry { return s.registry }

func (s *Supervisor) Establish(ctx context.Context, d core.DCSessionDescriptor) error {
	// DTLS 
	if d.LocalRole != core.RoleActive {
		return fmt.Errorf("pha 1: hiện chỉ hỗ trợ UE vai active")
	}
	secure, err := s.connector.Dial(ctx, d.RemoteAddr, d.RemoteFingerprint)
	if err != nil {
		return fmt.Errorf("pha 1 DTLS thất bại: %w", err)
	}

	// SCTP association trên nền DTLS 
	mgr, err := sctp.NewClient(secure)
	if err != nil {
		return fmt.Errorf("pha 2 SCTP thất bại: %w", err)
	}
	s.sctp = mgr

	//  open stream 
	for _, ch := range d.Channels {
		s.registry.Register(ch.StreamID, ch.SubProtocol) 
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