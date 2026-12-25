package bytedribble

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/bunsenmcdubbs/bytedribble/bencoding"
)

type TorrentMetrics interface {
	Uploaded() int
	Downloaded() int
	Left() int
}

type FakeMetrics struct {
	TotalSize int
}

func (m FakeMetrics) Uploaded() int {
	return 0
}
func (m FakeMetrics) Downloaded() int {
	return 0
}
func (m FakeMetrics) Left() int {
	return m.TotalSize
}

type TrackerClient struct {
	client   *http.Client
	target   Metainfo
	selfInfo PeerInfo
	metrics  TorrentMetrics

	mu        sync.Mutex
	peerCache []PeerInfo
}

func NewTrackerClient(client *http.Client, target Metainfo, self PeerInfo, metrics TorrentMetrics) *TrackerClient {
	return &TrackerClient{
		client:   client,
		target:   target,
		selfInfo: self,
		metrics:  metrics,
	}
}

func (c *TrackerClient) Run(ctx context.Context) error {
	interval, err := c.syncTracker(ctx, Empty)
	if err != nil {
		return err
	}
	syncTrackerTicker := time.NewTicker(interval)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-syncTrackerTicker.C:
			newInterval, err := c.syncTracker(ctx, Empty)
			if err != nil {
				// TODO consider swallowing this error
				return err
			}
			if newInterval != interval {
				syncTrackerTicker.Reset(newInterval)
			}
		}
	}
}

type Event string

const (
	Started   Event = "started"
	Stopped   Event = "stopped"
	Completed Event = "completed"
	Empty     Event = ""
)

// syncTracker syncs with the torrent's tracker. Uploads metrics and current progress and receives a peer list.
//
// See: https://www.bittorrent.org/beps/bep_0003.html#trackers
// TODO implement UDP tracker support https://www.bittorrent.org/beps/bep_0015.html
func (c *TrackerClient) syncTracker(ctx context.Context, event Event) (time.Duration, error) {
	req, err := c.createTrackerRequest(ctx, event)
	if err != nil {
		return 0, fmt.Errorf("failed to create tracker request: %w", err)
	}
	interval, peers, err := c.sendTrackerRequest(req)
	if err != nil {
		return 0, err
	}

	c.mu.Lock()
	c.peerCache = peers
	c.mu.Unlock()

	return interval, nil
}

func (c *TrackerClient) createTrackerRequest(ctx context.Context, event Event) (*http.Request, error) {
	query := url.Values{}
	query.Set("info_hash", string(c.target.InfoHash()))
	query.Set("peer_id", string(c.selfInfo.PeerID[:]))
	// TODO ip? (optional)
	query.Set("port", strconv.Itoa(c.selfInfo.Port))
	query.Set("uploaded", strconv.Itoa(c.metrics.Uploaded()))
	query.Set("downloaded", strconv.Itoa(c.metrics.Downloaded()))
	query.Set("left", strconv.Itoa(c.metrics.Left()))
	query.Set("compact", "1")
	if event != Empty {
		query.Set("event", string(event))
	}
	return http.NewRequestWithContext(ctx, http.MethodGet, c.target.TrackerURL.String()+"?"+query.Encode(), nil)
}

func (c *TrackerClient) sendTrackerRequest(req *http.Request) (interval time.Duration, peers []PeerInfo, err error) {
	var rawResp *http.Response
	var resp map[string]any
	defer func() {
		var trackerError *TrackerError
		if err != nil && !errors.As(err, &trackerError) {
			err = &TrackerError{
				Err:            err,
				HTTPRequest:    req,
				HTTPResponse:   rawResp,
				ParsedResponse: resp,
			}
		}
	}()

	rawResp, err = c.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	if rawResp.StatusCode != http.StatusOK {
		return 0, nil, fmt.Errorf("tracker responded with unexpected HTTP error code: %d", rawResp.StatusCode)
	}

	defer func() { _ = rawResp.Body.Close() }()
	resp, err = bencoding.UnmarshalDict(bufio.NewReader(rawResp.Body))
	if err != nil {
		return 0, nil, fmt.Errorf("parse tracker response: %w", err)
	}

	if failure, ok := resp["failure reason"]; ok {
		return 0, nil, fmt.Errorf("tracker rejected request: %s", failure.(string))
	}

	intervalSeconds, ok := resp["interval"].(int)
	if !ok {
		return 0, nil, errors.New("missing interval")
	}

	peers, err = parsePeers(resp["peers"])
	return time.Duration(intervalSeconds) * time.Second, peers, nil
}

// parsePeers accepts bencoding parsed output for tracker response's "peers" key which should
// either be a string (with ip and port for each peer concatenated together) for compact responses
// documented in BEP-23 or a list of dicts (with keys for peer id, ip, and port) for BEP-3
// original peer format responses.
func parsePeers(in any) ([]PeerInfo, error) {
	if peerDicts, ok := in.([]any); ok {
		var peers []PeerInfo
		for _, pd := range peerDicts {
			p := pd.(map[string]any)
			pi := PeerInfo{}
			if id, ok := p["peer id"].(string); !ok || len([]byte(id)) != peerIDLen {
				return nil, errors.New("missing valid peer id")
			} else {
				pi.PeerID = PeerIDFromString(id)
			}
			if ipString, ok := p["ip"].(string); !ok {
				return nil, errors.New("missing peer ip address")
			} else {
				pi.IP = net.ParseIP(ipString)
			}
			if port, ok := p["port"].(int); !ok {
				return nil, errors.New("missing peer port number")
			} else {
				pi.Port = port
			}
			peers = append(peers, pi)
		}
		return peers, nil
	} else if peerString, ok := in.(string); ok {
		var peers []PeerInfo
		if len(peerString)%6 != 0 {
			return nil, errors.New("invalid compact peer list")
		}
		for i := 0; i < len(peerString); i += 6 {
			peers = append(peers, PeerInfo{
				IP:   net.IPv4(peerString[i], peerString[i+1], peerString[i+2], peerString[i+3]),
				Port: int(binary.BigEndian.Uint16([]byte(peerString[i+4 : i+6]))),
			})
		}
		return peers, nil
	}
	return nil, errors.New("unrecognized peer list format")
}

func (c *TrackerClient) RequestNewPeers(ctx context.Context) ([]PeerInfo, error) {
	_, err := c.syncTracker(ctx, Empty)
	if err != nil {
		return nil, err
	}
	return c.Peers(), nil
}

func (c *TrackerClient) Peers() []PeerInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	peers := make([]PeerInfo, len(c.peerCache))
	copy(peers, c.peerCache)
	return peers
}

func (c *TrackerClient) Started(ctx context.Context) error {
	_, err := c.syncTracker(ctx, Started)
	return err
}

func (c *TrackerClient) Stopped(ctx context.Context) error {
	_, err := c.syncTracker(ctx, Stopped)
	return err
}

func (c *TrackerClient) Completed(ctx context.Context) error {
	_, err := c.syncTracker(ctx, Completed)
	return err
}

type TrackerError struct {
	Err            error
	HTTPRequest    *http.Request
	HTTPResponse   *http.Response
	ParsedResponse map[string]any
}

func (e *TrackerError) Error() string {
	if e == nil {
		return ""
	}
	return e.Err.Error()
}
