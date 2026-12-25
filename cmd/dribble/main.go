package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/bunsenmcdubbs/bytedribble"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug) // TODO configure via flag

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if len(os.Args) < 2 {
		slog.Error("not enough arguments")
		os.Exit(1)
	}

	cmd := cmdRun
	subArgs := os.Args[2:]
	switch os.Args[1] {
	case "run":
		cmd = cmdRun
	case "show-torrent-meta":
		cmd = cmdShowTorrentMeta
	case "show-peers":
		cmd = cmdShowPeers
	default:
		slog.Error("unrecognized command", "command", os.Args[1])
		os.Exit(2)
	}

	cmd(ctx, subArgs)
}

func cmdShowTorrentMeta(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("show-torrent-meta", flag.ExitOnError)
	_ = fs.Parse(args)
	meta := loadMetainfo(fs)

	if jsonOutput, err := json.MarshalIndent(meta, "", "  "); err != nil {
		log.Fatalln(err)
	} else {
		fmt.Println(string(jsonOutput))
	}
}

func cmdShowPeers(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("show-peers", flag.ExitOnError)
	_ = fs.Parse(args)
	meta := loadMetainfo(fs)

	tc := bytedribble.NewTrackerClient(http.DefaultClient, meta, bytedribble.PeerInfo{PeerID: bytedribble.RandPeerID()}, bytedribble.FakeMetrics{TotalSize: meta.TotalSizeBytes})
	peers, err := tc.RequestNewPeers(ctx)
	if err != nil {
		if trackerError, ok := errors.AsType[*bytedribble.TrackerError](err); ok {
			fmt.Println(trackerError.ParsedResponse)
		}
		slog.ErrorContext(ctx, "request new peers", "error", err)
		os.Exit(4)
	}
	fmt.Println("Peers:", peers)
}

func cmdRun(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	showSummary := fs.Bool("summary", true, "Show human-readable summary of torrent metadata")
	_ = fs.Parse(args)
	meta := loadMetainfo(fs)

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
}

func loadMetainfo(fs *flag.FlagSet) bytedribble.Metainfo {
	metainfoPath := fs.Arg(0)
	if metainfoPath == "" {
		slog.Error("missing path to torrent file")
		os.Exit(3)
	}
	metainfoFile, err := os.Open(metainfoPath)
	if err != nil {
		slog.Error("open metainfo file", "path", metainfoPath, "error", err)
		os.Exit(3)
	}
	defer func() { _ = metainfoFile.Close() }()

	meta, err := bytedribble.ParseMetainfo(metainfoFile)
	if err != nil {
		slog.Error("parse metainfo file", "path", metainfoPath, "error", err)
		os.Exit(3)
	}
	return meta
}
