package bytedribble

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPiece_NumBlocks(t *testing.T) {
	tests := []struct {
		name  string
		piece *Piece
		want  int
	}{
		{
			name:  "1 block",
			piece: &Piece{Size: 10, BlockSize: 10},
			want:  1,
		},
		{
			name:  "3 blocks",
			piece: &Piece{Size: 384, BlockSize: 128},
			want:  3,
		},
		{
			name:  "5 blocks with last one incomplete",
			piece: &Piece{Size: 223, BlockSize: 50},
			want:  5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.piece.NumBlocks())
		})
	}
}

func TestPiece_MissingBlocks(t *testing.T) {
	tests := []struct {
		name  string
		piece *Piece
		want  []Block
	}{
		{
			name:  "all missing",
			piece: &Piece{Index: 7, Size: 95, BlockSize: 25},
			want: []Block{
				Block{PieceIndex: 7, BeginOffset: 0, Length: 25},
				Block{PieceIndex: 7, BeginOffset: 25, Length: 25},
				Block{PieceIndex: 7, BeginOffset: 50, Length: 25},
				Block{PieceIndex: 7, BeginOffset: 75, Length: 20},
			},
		},
		{
			name: "partial",
			piece: func() *Piece {
				p := &Piece{Index: 7, Size: 95, BlockSize: 25}
				_ = p.AddBlockPayload(Block{PieceIndex: 7, BeginOffset: 25, Length: 25}, make([]byte, 25))
				_ = p.AddBlockPayload(Block{PieceIndex: 7, BeginOffset: 75, Length: 20}, make([]byte, 20))
				return p
			}(),
			want: []Block{
				Block{PieceIndex: 7, BeginOffset: 0, Length: 25},
				Block{PieceIndex: 7, BeginOffset: 50, Length: 25},
			},
		},
		{
			name: "all present",
			piece: func() *Piece {
				p := &Piece{Index: 3, Size: 50, BlockSize: 25}
				_ = p.AddBlockPayload(Block{PieceIndex: 3, BeginOffset: 0, Length: 25}, make([]byte, 25))
				_ = p.AddBlockPayload(Block{PieceIndex: 3, BeginOffset: 25, Length: 25}, make([]byte, 25))
				return p
			}(),
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.piece.MissingBlocks())
		})
	}
}
