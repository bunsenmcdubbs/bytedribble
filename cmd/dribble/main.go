package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"

	"github.com/bunsenmcdubbs/bytedribble"
	"github.com/bunsenmcdubbs/bytedribble/o11y"
)

func main() {
	var err error
	defer func() {
		if err != nil {
			slog.Error("failed", "error", err)
			os.Exit(1)
		}
	}()

	slog.SetLogLoggerLevel(slog.LevelDebug) // TODO configure via flag

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err = func() error {
		if len(os.Args) < 2 {
			return errors.New("not enough arguments")
		}

		var cmd func(context.Context, []string) error
		subArgs := os.Args[2:]
		switch os.Args[1] {
		case "run":
			cmd = cmdRun
		case "show-torrent-meta":
			cmd = cmdShowTorrentMeta
		case "show-peers":
			cmd = cmdShowPeers
		default:
			return fmt.Errorf("unrecognized command: %s", os.Args[1])
		}

		return cmd(ctx, subArgs)
	}()
}

func cmdShowTorrentMeta(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("show-torrent-meta", flag.ExitOnError)
	_ = fs.Parse(args)
	meta, err := loadMetainfo(fs)
	if err != nil {
		return err
	}

	if jsonOutput, err := json.MarshalIndent(meta, "", "  "); err != nil {
		return fmt.Errorf("marshal json output: %w", err)
	} else {
		fmt.Println(string(jsonOutput))
	}
	return nil
}

func cmdShowPeers(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("show-peers", flag.ExitOnError)
	_ = fs.Parse(args)
	meta, err := loadMetainfo(fs)
	if err != nil {
		return err
	}

	tc := bytedribble.NewTrackerClient(&http.Client{Transport: &o11y.LoggedRoundTripper{}}, meta, bytedribble.PeerInfo{PeerID: bytedribble.RandPeerID()}, bytedribble.FakeMetrics{TotalSize: meta.TotalSizeBytes})
	peers, err := tc.RequestNewPeers(ctx)
	if err != nil {
		if trackerError, ok := errors.AsType[*bytedribble.TrackerError](err); ok {
			fmt.Println(trackerError.ParsedResponse)
		}
		return fmt.Errorf("request new peers: %w", err)
	}
	fmt.Println("Peers:", peers)
	return nil
}

func cmdRun(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	showSummary := fs.Bool("summary", true, "Show human-readable summary of torrent metadata")
	_ = fs.Parse(args)
	meta, err := loadMetainfo(fs)
	if err != nil {
		return err
	}

	if *showSummary {
		fmt.Println("Tracker URL:", meta.TrackerURL.String())
		fmt.Println("Infohash (hex):", hex.EncodeToString(meta.InfoHash()))
		fmt.Println("Piece size (bytes):", meta.PieceSizeBytes)
	}

	d := bytedribble.NewDownloader(meta, bytedribble.PeerInfo{
		PeerID: bytedribble.PeerIDFromString("01234567890123456789"),
		IP:     nil,
		Port:   9424,
	})
	d.Start(ctx)
	return nil
}

func loadMetainfo(fs *flag.FlagSet) (bytedribble.Metainfo, error) {
	metainfoPath := fs.Arg(0)
	if metainfoPath == "" {
		return bytedribble.Metainfo{}, errors.New("missing path to torrent file")
	}
	metainfoFile, err := os.Open(metainfoPath)
	if err != nil {
		return bytedribble.Metainfo{}, fmt.Errorf("open metainfo file %s: %w", metainfoPath, err)
	}
	defer func() { _ = metainfoFile.Close() }()

	meta, err := bytedribble.ParseMetainfo(metainfoFile)
	if err != nil {
		return bytedribble.Metainfo{}, fmt.Errorf("parse metainfo file %s: %w", metainfoPath, err)
	}
	return meta, nil
}
