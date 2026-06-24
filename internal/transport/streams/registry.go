// Package streams là Stream Registry (Nhóm 2 — pha 3): phân loại BDC/ADC và giữ
// handle stream thật. Là điểm bàn giao cho Nhóm 3 (BDC) / Nhóm 4 (ADC) sau này.
package streams

import (
	"io"
	"sort"
	"sync"

	"dcmtsi-ue/internal/core"
)

// Entry — một stream đã đăng ký (kèm handle sau khi mở).
type Entry struct {
	StreamID    uint16
	Type        core.DCType
	SubProtocol string
	Handle      io.ReadWriteCloser // *sctp.Stream sau khi OpenStream (Spike 3)
}

type Registry struct {
	mu      sync.RWMutex
	entries map[uint16]Entry
}

func New() *Registry { return &Registry{entries: make(map[uint16]Entry)} }

// Register thêm metadata + TỰ phân loại theo core.ClassifyStream.
func (r *Registry) Register(id uint16, subProtocol string) Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := Entry{StreamID: id, Type: core.ClassifyStream(id), SubProtocol: subProtocol}
	r.entries[id] = e
	return e
}

// Attach gắn stream thật vào entry đã đăng ký.
func (r *Registry) Attach(id uint16, h io.ReadWriteCloser) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.entries[id]
	e.Handle = h
	r.entries[id] = e
}

func (r *Registry) Get(id uint16) (Entry, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.entries[id]
	return e, ok
}

func (r *Registry) Bootstrap() []Entry   { return r.filter(core.DCBootstrap) }
func (r *Registry) Application() []Entry { return r.filter(core.DCApplication) }

func (r *Registry) filter(t core.DCType) []Entry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Entry, 0)
	for _, e := range r.entries {
		if e.Type == t {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StreamID < out[j].StreamID })
	return out
}