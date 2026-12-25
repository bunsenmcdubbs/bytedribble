package bytedribble

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseMetainfo_Ubuntu(t *testing.T) {
	f, err := os.Open("testdata/ubuntu-22.04.1-live-server-amd64.iso.torrent")
	if err != nil {
		t.Fatal(err)
	}

	meta, err := ParseMetainfo(f)
	require.NoError(t, err)
	assert.Equal(t, "https://torrent.ubuntu.com/announce", meta.TrackerURL.String())
	assert.Equal(t, "ubuntu-22.04.1-live-server-amd64.iso", meta.Name)
	assert.Len(t, meta.Hashes, 5627)
	assert.Equal(t, 1474873344, meta.TotalSizeBytes)
}
