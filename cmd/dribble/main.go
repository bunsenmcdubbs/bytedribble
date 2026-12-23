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
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if len(os.Args) < 2 {
		log.Fatalln("not enough arguments")
	}

	cmd := cmdRun
	subArgs := os.Args[2:]
	switch os.Args[1] {
	case "run":
		cmd = cmdRun
	case "show":
		cmd = cmdShow
	default:
		log.Fatalln("unrecognized command: " + os.Args[1])
	}

	cmd(ctx, subArgs)
}

func cmdShow(_ context.Context, args []string) {
	fs := flag.NewFlagSet("show", flag.ExitOnError)
	fs.Parse(args)
	meta, err := loadMetainfo(fs)
	if err != nil {
		log.Fatalln(err)
	}

	if jsonOutput, err := json.MarshalIndent(meta, "", "  "); err != nil {
		log.Fatalln(err)
	} else {
		fmt.Println(string(jsonOutput))
	}
}

func cmdRun(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	showSummary := fs.Bool("summary", true, "Show human-readable summary of torrent metadata")
	fs.Parse(args)
	meta, err := loadMetainfo(fs)
	if err != nil {
		log.Fatalln(err)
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
}

func loadMetainfo(fs *flag.FlagSet) (bytedribble.Metainfo, error) {
	metainfoPath := fs.Arg(0)
	if metainfoPath == "" {
		log.Fatalln("missing path to torrent file")
		return bytedribble.Metainfo{}, errors.New("missing path to torrent file")
	}
	metainfoFile, err := os.Open(metainfoPath)
	if err != nil {
		return bytedribble.Metainfo{}, err
	}
	defer metainfoFile.Close()

	meta, err := bytedribble.ParseMetainfo(metainfoFile)
	if err != nil {
		return bytedribble.Metainfo{}, err
	}
	return meta, nil
}
