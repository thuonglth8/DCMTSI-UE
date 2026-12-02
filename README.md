# DCMTSI-UE

A small Go prototype of the **transport layer** for IMS data channels on the user-device (UE) side.
It sets up an encrypted connection to a peer, runs SCTP over it, opens several numbered streams, and
sorts those streams into "bootstrap" and "application" channels.

## Overview (for non-experts)

Newer phone calls over IMS (the network behind VoLTE/VoNR) can carry **data channels** next to
voice and video. Apps can use these channels to send data during a call. 3GPP calls a phone client
that supports this a *DCMTSI client*. *UE* (User Equipment) means the phone, and *MF* (Media
Function) is the network node the phone talks to.

To open data channels, the phone has to:

1. **Make an encrypted connection** to the MF using **DTLS** (TLS for UDP).
2. **Run SCTP inside that connection.** SCTP is a transport protocol that can carry many independent
   message streams over one connection.
3. **Open streams** and label each one. In this code, streams with an ID below 1000 count as
   *bootstrap* data channels (BDC). All other streams count as *application* data channels (ADC).

This repository implements those three steps in Go and shows them end to end with a local echo peer.

## Features

What the code actually does:

- **Per-run certificate identity.** Each endpoint makes a self-signed certificate at startup
  (`pion/dtls` `selfsign`). No certificate authority (CA) is used.
- **SDP-style fingerprint.** Computes the SHA-256 fingerprint of the certificate, written as
  uppercase hex separated by colons. This is the format of the SDP line `a=fingerprint:sha-256`
  (`internal/transport/dtls/fingerprint.go`).
- **DTLS with fingerprint pinning and mutual authentication.**
  - The client (UE, "active" role) checks that the server's certificate matches the expected fingerprint.
  - The server (simulated MF, "passive" role) requires a client certificate and checks its fingerprint too.
  - CA validation is turned off on purpose (`InsecureSkipVerify: true`). The custom
    `VerifyPeerCertificate` fingerprint check replaces it.
- **SCTP over DTLS.** An SCTP association runs in user space on top of the DTLS connection
  (`pion/sctp`, 1 MiB receive buffer). The code comment cites RFC 8261 for this design.
- **Multiple streams on one association.** Streams are opened by ID with PPID 53 (WebRTC Binary).
  The demo opens streams `0` and `1000` and sends a message on each one.
- **Stream registry.** A thread-safe registry (`sync.RWMutex`) stores, for each stream: its ID, its
  BDC/ADC type, its sub-protocol and a read/write handle. Entries can be listed by type, sorted by ID.
- **Three-phase supervisor.** `transport.Supervisor.Establish` runs DTLS → SCTP → open and register
  the streams. Each phase returns a wrapped error that names the phase that failed.
- **Demo with a simulated peer.** `cmd/dcmtsi-ue` starts a fake MF on `127.0.0.1` (random UDP port).
  The UE connects to it, sends `PING#<id>` on each stream and prints the echoed reply and the BDC/ADC
  classification.

## Tech stack

| Item | Details |
|---|---|
| Language | Go (`go.mod` declares `go 1.25.7`) |
| DTLS | [`github.com/pion/dtls/v2`](https://github.com/pion/dtls) v2.2.12 |
| SCTP | [`github.com/pion/sctp`](https://github.com/pion/sctp) v1.8.9 |
| Logging (SCTP) | `github.com/pion/logging` v0.2.2 |
| Transport | UDP on localhost (demo) |

## Architecture

```mermaid
flowchart LR
    subgraph Demo["cmd/dcmtsi-ue (one process)"]
        direction LR
        Desc["DCSessionDescriptor<br/>(hard-coded, stands in for SDP)"]

        subgraph UE["UE side"]
            Sup["transport.Supervisor"]
            Conn["dtls.Connector<br/>Dial (active)"]
            Mgr["sctp.Manager<br/>client"]
            Reg["streams.Registry<br/>BDC / ADC"]
        end

        subgraph MF["Simulated MF"]
            Lis["dtls.Connector<br/>Listen (passive)"]
            Srv["sctp.Manager<br/>server"]
            Echo["echo goroutine<br/>per stream"]
        end
    end

    Desc --> Sup
    Sup -->|"phase 1"| Conn
    Sup -->|"phase 2"| Mgr
    Sup -->|"phase 3"| Reg
    Conn <-->|"DTLS over UDP<br/>fingerprint check both ways"| Lis
    Mgr <-->|"SCTP association<br/>streams 0 and 1000"| Srv
    Srv --> Echo
```

Order of the calls in `Establish`:

1. **Phase 1, DTLS.** `Connector.Dial` → `pion.DialWithContext` returns an encrypted `net.Conn`.
2. **Phase 2, SCTP.** `sctp.NewClient(conn)` blocks until the SCTP association is up.
3. **Phase 3, streams.** For each channel in the descriptor:
   - `Registry.Register` stores the stream and classifies it as BDC or ADC.
   - `Manager.OpenStream` opens the stream.
   - `Registry.Attach` stores the stream handle in the registry.

Note that SCTP streams are opened implicitly. The peer only sees a new stream when the first DATA
chunk for that stream ID arrives. That is why the simulated MF's `AcceptStream` returns only after
the UE writes to the stream.

## Project structure

```
DCMTSI-UE/
├── cmd/dcmtsi-ue/main.go          # Demo: simulated MF + UE, runs the 3 phases, echo test
├── internal/
│   ├── core/
│   │   ├── descriptor.go          # DCSessionDescriptor, DataChannelDesc, DTLSRole (shared types)
│   │   └── channel.go             # DCType (BDC/ADC) and ClassifyStream (ID < 1000 → BDC)
│   └── transport/
│       ├── supervisor.go          # Supervisor: runs DTLS → SCTP → streams
│       ├── dtls/
│       │   ├── connector.go       # Dial (active) / Listen (passive), pion DTLS configs
│       │   └── fingerprint.go     # Self-signed cert, SHA-256 fingerprint, peer verifier
│       ├── sctp/manager.go        # SCTP client/server association, OpenStream/AcceptStream
│       └── streams/registry.go    # Thread-safe stream registry and BDC/ADC filtering
├── go.mod
└── go.sum
```

Code comments and console output are in **Vietnamese**. The comments refer to "Nhóm 1–4" (groups 1–4)
and "Spike 1–3". This package covers Group 2 (transport). Group 1 (SDP), Group 3 (BDC) and Group 4
(ADC) are not part of this repository. [TODO: explain what the groups and spikes mean.]

## Build and run

Requirements: Go 1.25.7 or newer. `go.mod` sets this version. Newer Go toolchains can download the
required version automatically.

```bash
cd DCMTSI-UE
go mod download        # fetch pion dependencies
go build ./...         # compile all packages
go run ./cmd/dcmtsi-ue # run the demo
```

What the demo does:

- It prints the first characters of both fingerprints.
- It confirms the DTLS and SCTP setup (`[CHECK 1]`, `[CHECK 2]`).
- It sends `PING#0` and `PING#1000` and prints the echoed replies (`[CHECK 3]`).
- It lists stream 0 as BDC (sub-protocol `http`) and stream 1000 as ADC.

Connection setup times out after 5 seconds. Each echo read times out after 3 seconds.


> Note: at the last commit, `go.mod` was older (`go 1.22`, no `pion/logging`) and `go.sum` was not
> committed. If a fresh clone does not build, run `go mod tidy`.
