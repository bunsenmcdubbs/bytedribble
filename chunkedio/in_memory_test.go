package chunkedio

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemory_PutChunk(t *testing.T) {
	type args struct {
		b       []byte
		chunkID int
	}
	tests := []struct {
		name    string
		m       *InMemory
		args    args
		wantErr require.ErrorAssertionFunc
	}{
		{
			name:    "invalid chunkID (<0)",
			m:       NewInMemory(10),
			args:    args{b: []byte("test"), chunkID: -10},
			wantErr: require.Error,
		},
		{
			name:    "invalid chunkID (>max)",
			m:       NewInMemory(100),
			args:    args{b: []byte("test"), chunkID: 200},
			wantErr: require.Error,
		},
		{
			name: "cannot rewrite chunk",
			m: func() *InMemory {
				m := NewInMemory(10)
				require.NoError(t, m.PutChunk([]byte("test"), 3))
				return m
			}(),
			args:    args{b: []byte("overwrite"), chunkID: 3},
			wantErr: require.Error,
		},
		{
			name:    "cannot write empty chunk",
			m:       NewInMemory(100),
			args:    args{b: []byte{}, chunkID: 3},
			wantErr: require.Error,
		},
		{
			name:    "cannot write nil chunk",
			m:       NewInMemory(100),
			args:    args{b: nil, chunkID: 3},
			wantErr: require.Error,
		},
		{
			name:    "add chunk",
			m:       NewInMemory(4),
			args:    args{b: []byte("hello, world!"), chunkID: 2},
			wantErr: require.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, tt.m.PutChunk(tt.args.b, tt.args.chunkID))
		})
	}
}

func TestInMemory_Finalize(t *testing.T) {
	tests := []struct {
		name    string
		m       *InMemory
		wantErr require.ErrorAssertionFunc
	}{
		{
			name:    "incomplete (missing all chunks)",
			m:       NewInMemory(13),
			wantErr: require.Error,
		},
		{
			name: "incomplete (missing all chunks)",
			m: func() *InMemory {
				m := NewInMemory(3)
				require.NoError(t, m.PutChunk([]byte("data for chunk"), 2))
				return m
			}(),
			wantErr: require.Error,
		},
		{
			name: "success",
			m: func() *InMemory {
				m := NewInMemory(2)
				require.NoError(t, m.PutChunk([]byte("data for chunk 1"), 1))
				require.NoError(t, m.PutChunk([]byte("data for chunk 0"), 0))
				return m
			}(),
			wantErr: require.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, tt.m.Finalize())
		})
	}
}

func TestInMemory_Reader(t *testing.T) {
	tests := []struct {
		name      string
		m         *InMemory
		wantErr   require.ErrorAssertionFunc
		wantBytes []byte
	}{
		{
			name:    "incomplete (missing all chunks)",
			m:       NewInMemory(10),
			wantErr: require.Error,
		},
		{
			name: "incomplete (missing some chunks)",
			m: func() *InMemory {
				m := NewInMemory(3)
				require.NoError(t, m.PutChunk([]byte("chunk 1"), 1))
				return m
			}(),
			wantErr: require.Error,
		},
		{
			name: "success",
			m: func() *InMemory {
				m := NewInMemory(4)
				require.NoError(t, m.PutChunk([]byte("data for chunk 0"), 0))
				require.NoError(t, m.PutChunk([]byte("chunk 3"), 3))
				require.NoError(t, m.PutChunk([]byte("chunk 1"), 1))
				require.NoError(t, m.PutChunk([]byte("2222"), 2))
				require.NoError(t, m.Finalize())
				return m
			}(),
			wantErr:   require.NoError,
			wantBytes: []byte("data for chunk 0chunk 12222chunk 3"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := tt.m.Reader()
			tt.wantErr(t, err)
			if tt.wantBytes != nil {
				got, err := io.ReadAll(r)
				require.NoError(t, err)
				assert.Equal(t, tt.wantBytes, got)
			}
		})
	}
}
