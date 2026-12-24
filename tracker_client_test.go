package bytedribble

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"net"
	"testing"
)

func Test_parsePeers(t *testing.T) {
	tests := []struct {
		name    string
		arg     any
		want    []PeerInfo
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "nil",
			wantErr: assert.Error,
		},
		{
			name:    "empty array (original format)",
			arg:     []any{},
			wantErr: assert.NoError,
		},
		{
			name:    "empty string (compact format)",
			arg:     "",
			wantErr: assert.NoError,
		},
		{
			name: "2 peers (original format)",
			arg: []any{
				map[string]any{
					"peer id": "01234567890123456789",
					"ip":      "192.0.0.1",
					"port":    1234,
				},
				map[string]any{
					"peer id": "qwertyuiopasdfghjklz",
					"ip":      "192.0.0.2",
					"port":    5678,
				},
			},
			want: []PeerInfo{
				{
					PeerID: PeerIDFromString("01234567890123456789"),
					IP:     net.ParseIP("192.0.0.1"),
					Port:   1234,
				},
				{

					PeerID: PeerIDFromString("qwertyuiopasdfghjklz"),
					IP:     net.ParseIP("192.0.0.2"),
					Port:   5678,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "2 peers (compact format)",
			arg:  string([]byte{192, 0, 0, 1, 0, 255, 168, 10, 11, 12, 2, 10}),
			want: []PeerInfo{
				{
					IP:   net.ParseIP("192.0.0.1"),
					Port: 255,
				},
				{
					IP:   net.ParseIP("168.10.11.12"),
					Port: 522,
				},
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parsePeers(tt.arg)
			tt.wantErr(t, gotErr, fmt.Sprintf("parsePeers(%v)", tt.arg))
			assert.Equal(t, tt.want, got, fmt.Sprintf("parsePeers(%v)", tt.arg))
		})
	}
}
