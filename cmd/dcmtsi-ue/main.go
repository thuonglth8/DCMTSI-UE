// DTLS Connector -> SCTP association  -> Open stream for BDC and ADC.
// UE:  DTLS Dial ─► SCTP Client (association) ─► OpenStream(id) ─► Write/Read
// MF:  DTLS Accept ─► SCTP Server (association) ─► AcceptStream ─► Echo
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"

	"dcmtsi-ue/internal/core"
	"dcmtsi-ue/internal/transport"
	"dcmtsi-ue/internal/transport/dtls"
	"dcmtsi-ue/internal/transport/sctp"
)

func main() {
	fmt.Println("===== DCMTSI-UE =====")

	// UE create 1 DTLS identity
	ue, err := transport.NewSupervisor()
	must(err)
	ueFp := ue.LocalFingerprint()

	// MF: listen chờ DTLS Dial từ UE
	mf, err := dtls.NewConnector()
	must(err)
	mfFp := mf.Fingerprint()
	listener, err := mf.Listen("127.0.0.1:0", ueFp)
	must(err)
	defer listener.Close()
	mfAddr := listener.Addr().String()

	// MF goroutine
	go runMF(listener)

	// SDP
	desc := core.DCSessionDescriptor{
		RemoteAddr:        mfAddr,
		RemoteFingerprint: mfFp,
		LocalRole:         core.RoleActive,
		SCTPPort:          5000,
		MaxMessageSize:    262144,
		Channels: []core.DataChannelDesc{
			{StreamID: 0, SubProtocol: "http", Ordered: true}, 
			{StreamID: 1000, SubProtocol: "", Ordered: true}, 
		},
	}
	fmt.Printf("[SDP] UE fp %s…  /  MF fp %s…\n", ueFp[:11], mfFp[:11])

	// Establish DTLS and SCTP between UE and MF 
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := ue.Establish(ctx, desc); err != nil {
		fmt.Println("LỖI:", err)
		return
	}
	fmt.Println("Done DTLS Connector with MF )")
	fmt.Println("Done SCTP association with MF")

	// Exchange data via stream
	fmt.Println("[CHECK 3] sinh & dùng SCTP streams:")
	exchange(ue, 0)
	exchange(ue, 1000)

	// ---- In phân loại BDC/ADC ----
	fmt.Println("Phân loại stream trong Registry:")
	for _, e := range ue.Registry().Bootstrap() {
		fmt.Printf("   stream %-4d -> %s (subprotocol=%q)\n", e.StreamID, e.Type, e.SubProtocol)
	}
	for _, e := range ue.Registry().Application() {
		fmt.Printf("   stream %-4d -> %s\n", e.StreamID, e.Type)
	}
	ue.Close()
}

func exchange(ue *transport.Supervisor, id uint16) {
	e, ok := ue.Registry().Get(id)
	if !ok || e.Handle == nil {
		fmt.Printf("   stream %d: chưa mở\n", id)
		return
	}
	if d, ok := e.Handle.(interface{ SetReadDeadline(time.Time) error }); ok {
		d.SetReadDeadline(time.Now().Add(3 * time.Second))
	}
	msg := fmt.Sprintf("PING#%d", id)
	e.Handle.Write([]byte(msg))
	buf := make([]byte, 64)
	n, err := e.Handle.Read(buf)
	if err != nil {
		fmt.Printf("   stream %-4d: gửi %q — LỖI đọc echo: %v\n", id, msg, err)
		return
	}
	fmt.Printf("   stream %-4d: gửi %q  ⟶  nhận echo %q\n", id, msg, string(buf[:n]))
}

func runMF(listener net.Listener) {
	conn, err := listener.Accept() // DTLS handshake phía server
	if err != nil {
		return
	}
	srv, err := sctp.NewServer(conn) // SCTP server (block tới khi association up)
	if err != nil {
		return
	}
	for {
		st, err := srv.AcceptStream() // trả về khi DATA đầu của 1 stream mới tới
		if err != nil {
			return
		}
		go echo(st)
	}
}

func echo(s io.ReadWriteCloser) {
	buf := make([]byte, 1024)
	for {
		n, err := s.Read(buf)
		if err != nil {
			return
		}
		s.Write(buf[:n]) // echo nguyên văn
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}