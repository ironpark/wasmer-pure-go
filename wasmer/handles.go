package wasmer

import (
	"slices"
	"sync"
	"sync/atomic"
)

// handleTable maps the small integers handed to C as callback data to Go
// values. Lookups happen on every callback, possibly from many goroutines at
// once, so they take no lock: entries live in fixed-size chunks, which are
// never moved, and are published through atomic pointers. Adding and
// removing entries is serialized.
type handleTable[T any] struct {
	mu     sync.Mutex
	slab   slab
	chunks atomic.Pointer[[]*handleChunk[T]]
}

const handleChunkSize = 256

type handleChunk[T any] [handleChunkSize]atomic.Pointer[T]

func (t *handleTable[T]) add(v T) uintptr {
	t.mu.Lock()
	defer t.mu.Unlock()
	idx := t.slab.allocate()
	var chunks []*handleChunk[T]
	if p := t.chunks.Load(); p != nil {
		chunks = *p
	}
	for idx/handleChunkSize >= len(chunks) {
		// Lookups may still read the old slice: grow a copy.
		chunks = append(slices.Clip(chunks), new(handleChunk[T]))
		t.chunks.Store(&chunks)
	}
	chunks[idx/handleChunkSize][idx%handleChunkSize].Store(&v)
	return uintptr(idx)
}

// get returns the value added as idx, or the zero value if there is none.
func (t *handleTable[T]) get(idx uintptr) T {
	var zero T
	p := t.chunks.Load()
	if p == nil || idx/handleChunkSize >= uintptr(len(*p)) {
		return zero
	}
	v := (*p)[idx/handleChunkSize][idx%handleChunkSize].Load()
	if v == nil {
		return zero
	}
	return *v
}

func (t *handleTable[T]) remove(idx uintptr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if p := t.chunks.Load(); p != nil && idx/handleChunkSize < uintptr(len(*p)) {
		(*p)[idx/handleChunkSize][idx%handleChunkSize].Store(nil)
	}
	t.slab.deallocate(int(idx))
}

// slab allocates the indices of a handleTable, reusing freed ones.
type slab struct {
	list []int
	next int
}

func (s *slab) allocate() int {
	if s.next == len(s.list) {
		s.list = append(s.list, s.next+1)
	}
	ret := s.next
	s.next = s.list[ret]
	return ret
}

func (s *slab) deallocate(slot int) {
	s.list[slot] = s.next
	s.next = slot
}
