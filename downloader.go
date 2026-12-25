package bytedribble

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/bunsenmcdubbs/bytedribble/o11y"
	"golang.org/x/sync/errgroup"
)

type Downloader struct {
	tc     *TrackerClient
	target Metainfo
	self   PeerInfo
}

func NewDownloader(target Metainfo, self PeerInfo) *Downloader {
	d := &Downloader{
		tc:     NewTrackerClient(&http.Client{Transport: &o11y.LoggedRoundTripper{}}, target, self, FakeMetrics{TotalSize: target.TotalSizeBytes}),
		target: target,
		self:   self,
	}
	return d
}

func (d *Downloader) Start(ctx context.Context) {
	go func() {
		for {
			err := d.tc.Run(ctx)
			if errors.Is(err, context.Canceled) {
				return
			}
			slog.ErrorContext(ctx, "Sync tracker error", "error", err)
		}
	}()

	peers, err := d.tc.RequestNewPeers(ctx) // TODO better peer list API
	if err != nil {
		// TODO better error handling
		slog.WarnContext(ctx, "Failed to get new peers", "error", err)
	}

	// TODO refactor this into a more legible, resilient, and correct form
	var pieceMu sync.Mutex
	pending := make(map[uint32]*Piece)
	inProgress := make(map[uint32]*Piece)
	complete := make(map[uint32]*Piece)
	for idx, hash := range d.target.Hashes {
		size := d.target.TotalSizeBytes % d.target.PieceSizeBytes
		if idx != len(d.target.Hashes)-1 {
			size = d.target.PieceSizeBytes
		}
		pending[uint32(idx)] = &Piece{
			Index:     uint32(idx),
			Size:      uint32(size),
			BlockSize: DefaultBlockLength,
			Hash:      hash,
		}
		slog.DebugContext(ctx, "Pending piece", "pending", pending[uint32(idx)])
	}

	startNextPiece := func() *Piece {
		pieceMu.Lock()
		defer pieceMu.Unlock()
		for _, next := range pending {
			delete(pending, next.Index)
			inProgress[next.Index] = next
			return next
		}
		return nil
	}
	var doneOnce sync.Once
	doneC := make(chan struct{})
	completePiece := func(p *Piece) {
		pieceMu.Lock()
		defer pieceMu.Unlock()
		delete(inProgress, p.Index)
		complete[p.Index] = p
		// TODO announce HAVE piece to all peers
		slog.DebugContext(ctx, "Finished piece", "piece", p)
		if len(pending) == 0 && len(inProgress) == 0 {
			slog.InfoContext(ctx, "Done with all pieces")
			doneOnce.Do(func() {
				close(doneC)
			})
		}
	}
	failPiece := func(p *Piece) {
		pieceMu.Lock()
		defer pieceMu.Unlock()
		delete(inProgress, p.Index)
		// TODO maybe this doesn't work?
		p.Reset()
		pending[p.Index] = p
	}

	workersGroup, workersCtx := errgroup.WithContext(ctx)
	workersGroup.SetLimit(2) // TODO configure this limit

	var workersMu sync.Mutex
	workers := make(map[PeerID]*Worker)

	for _, info := range peers {
		slog.DebugContext(ctx, "Attempting to connect", "peer", info)
		if info.PeerID == d.self.PeerID {
			continue
		}
		func(info PeerInfo) {
			workersGroup.Go(func() (err error) {
				defer func() {
					if err != nil {
						slog.DebugContext(ctx, "peer disconnected", "peer", info, "error", err)
						err = nil
						workersMu.Lock()
						delete(workers, info.PeerID)
						workersMu.Unlock()
					}
				}()

				workersMu.Lock()
				if _, exists := workers[info.PeerID]; exists {
					// TODO eat this error
					return errors.New("already connected")
				}
				peer := NewPeer(info, d.self.PeerID, d.target.InfoHash(), len(d.target.Hashes))
				worker := NewWorker(peer)
				worker.SetCallback(func(piece *Piece, err error) {
					if err != nil {
						slog.ErrorContext(ctx, "failed download", "error", err)
						failPiece(piece)
					} else {
						completePiece(piece)
					}
					next := startNextPiece()
					if next != nil {
						worker.RequestPiece(next)
					}
				})
				workers[info.PeerID] = worker
				workersMu.Unlock()

				if err = peer.Initialize(workersCtx); err != nil {
					return fmt.Errorf("unable to initialize connection: %w", err)
				}

				go func() {
					if err := worker.Run(ctx); err != nil {
						slog.ErrorContext(ctx, "worker run failed", "error", err)
					}
				}()
				next := startNextPiece()
				if next != nil {
					worker.RequestPiece(next)
				}
				<-doneC
				return nil
			})
		}(info)
	}

	slog.InfoContext(ctx, "Workers finished!", "error", workersGroup.Wait())
	slog.InfoContext(ctx, "Notified tracker", "error", d.tc.Completed(ctx))
	// Lock forever! We are done now.
	pieceMu.Lock()

	// TODO support multi-file torrents
	// TODO default to torrent file name, not time-prefixed
	f, err := os.Create(time.Now().Format(time.RFC3339) + d.target.Name)
	if err != nil {
		slog.WarnContext(ctx, "Unable to create file", "filename", d.target.Name, "error", err)
		return
	}
	defer func() { _ = f.Close() }()
	slog.InfoContext(ctx, "Writing downloaded file to disk", "filename", f.Name())

	for idx := range d.target.Hashes {
		p, ok := complete[uint32(idx)]
		if !ok {
			slog.WarnContext(ctx, "Missing piece", "index", idx)
			return
		}
		if !p.Valid() {
			slog.WarnContext(ctx, "So-called 'completed' piece is invalid", "piece", p)
			return
		}
		if _, err = f.Write(p.Payload()); err != nil {
			slog.WarnContext(ctx, "Failed to write piece to file", "piece", p, "error", err)
			return
		}
	}

}
