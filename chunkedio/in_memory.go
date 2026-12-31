package chunkedio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"
)

type InMemory struct {
	mu             sync.Mutex
	chunks         [][]byte
	totalNumChunks int
	done           bool
}

func NewInMemory(numChunks int) *InMemory {
	return &InMemory{
		chunks:         make([][]byte, numChunks),
		totalNumChunks: numChunks,
	}
}

// PutChunk saves provided byte array as chunk. Returns error if chunk has already been written. Provided byte array is retained.
func (m *InMemory) PutChunk(b []byte, chunkID int) error {
	// TODO return bool for ready-to-finalize
	m.mu.Lock()
	defer m.mu.Unlock()
	if chunkID < 0 || chunkID >= m.totalNumChunks {
		return errors.New("invalid chunkID")
	}
	if m.chunks[chunkID] != nil {
		return errors.New("chunk already written")
	}
	if len(b) == 0 {
		return errors.New("chunk cannot be empty")
	}
	m.chunks[chunkID] = b
	return nil
}

// GetChunk returns a chunk that is retained by InMemory. Do not mutate
func (m *InMemory) GetChunk(chunkID int) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.chunks[chunkID]
	if b == nil {
		return nil, errors.New("missing chunk")
	}
	return b, nil
}

func (m *InMemory) Finalize() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for chunkID := 0; chunkID < m.totalNumChunks; chunkID += 1 {
		if m.chunks[chunkID] == nil {
			return fmt.Errorf("missing chunk: %d", chunkID)
		}
	}
	m.done = true
	return nil
}

// Reader returns an io.Reader for reading the entire file after all chunks are completed
func (m *InMemory) Reader() (io.Reader, error) {
	if !m.done {
		return nil, errors.New("missing chunk(s)")
	}
	readers := make([]io.Reader, m.totalNumChunks)
	for chunkID := 0; chunkID < m.totalNumChunks; chunkID += 1 {
		readers[chunkID] = bytes.NewReader(m.chunks[chunkID])
	}
	return io.MultiReader(readers...), nil
}
