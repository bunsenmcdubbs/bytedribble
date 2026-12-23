package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/bunsenmcdubbs/bytedribble"
	"log"
	"os"
	"os/signal"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "Print diagnostic information about the torrent and data file (if any). Does not make any mutations or network calls.")
	showSummary := flag.Bool("summary", false, "Show human-readable summary of torrent metadata")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	metainfoPath := flag.Arg(0)
	if metainfoPath == "" {
		log.Fatalln("missing path to torrent file")
	}

	metainfoFile, err := os.Open(metainfoPath)
	if err != nil {
		log.Fatalln(err)
	}
	defer metainfoFile.Close()

	meta, err := bytedribble.ParseMetainfo(metainfoFile)
	if err != nil {
		log.Fatalln(err)
	}

	if *showSummary {
		fmt.Println("Tracker URL:", meta.TrackerURL.String())
		fmt.Println("Infohash (hex):", hex.EncodeToString(meta.InfoHash()))
		fmt.Println("Piece size (bytes):", meta.PieceSizeBytes)
	}

	if *dryRun {
		if jsonOutput, err := json.MarshalIndent(meta, "", "  "); err != nil {
			log.Fatalln(err)
		} else {
			fmt.Println(string(jsonOutput))
		}
		os.Exit(0)
	}

	d := bytedribble.NewDownloader(meta, bytedribble.PeerInfo{
		PeerID: bytedribble.PeerIDFromString("01234567890123456789"),
		IP:     nil,
		Port:   9424,
	})
	d.Start(ctx)
}
