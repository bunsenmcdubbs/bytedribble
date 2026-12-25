package bencoding

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		raw     []byte
		want    any
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "invalid number (0 padding)",
			raw:     []byte("i010e"),
			wantErr: assert.Error,
		},
		{
			name:    "invalid number (invalid contents)",
			raw:     []byte("i3f23e"),
			wantErr: assert.Error,
		},
		{
			name:    "invalid number (missing i)",
			raw:     []byte("33e"),
			wantErr: assert.Error,
		},
		{
			name:    "invalid number (missing e)",
			raw:     []byte("i33"),
			wantErr: assert.Error,
		},
		{
			name:    "invalid string (length mismatch)",
			raw:     []byte("18:hello"),
			wantErr: assert.Error,
		},
		{
			name:    "invalid map (dangling key)",
			raw:     []byte("d3:key5:value8:danglinge"),
			wantErr: assert.Error,
		},
	}
	for _, tc := range testCases {
		tests = append(tests, struct {
			name    string
			raw     []byte
			want    any
			wantErr assert.ErrorAssertionFunc
		}{name: tc.name, raw: tc.bytes, want: tc.value, wantErr: assert.NoError})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Unmarshal(bytes.NewReader(tt.raw))
			if !tt.wantErr(t, err, fmt.Sprintf("Unmarshal(%s)", tt.raw)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Unmarshal(%s)", tt.raw)
		})
	}
}
