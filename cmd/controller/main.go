package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/theweebsamurai/pocketgrid/internal/controller"
)

func main() {
	var listen, dataDir, joinToken, adminToken string
	var offlineAfter time.Duration
	flag.StringVar(&listen, "listen", ":8787", "HTTP listen address")
	flag.StringVar(&dataDir, "data-dir", defaultDataDir(), "directory for controller state")
	flag.StringVar(&joinToken, "join-token", os.Getenv("POCKETGRID_JOIN_TOKEN"), "one-time/shared enrollment token (or POCKETGRID_JOIN_TOKEN)")
	flag.StringVar(&adminToken, "admin-token", os.Getenv("POCKETGRID_ADMIN_TOKEN"), "operator API token (or POCKETGRID_ADMIN_TOKEN)")
	flag.DurationVar(&offlineAfter, "offline-after", 60*time.Second, "mark nodes offline after this time without a heartbeat")
	flag.Parse()
	if joinToken == "" || adminToken == "" {
		log.Fatal("-join-token and -admin-token are required (use different long random values)")
	}
	store, err := controller.Open(filepath.Join(dataDir, "nodes.json"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PocketGrid controller listening on %s\n", listen)
	log.Fatal(http.ListenAndServe(listen, controller.NewServer(store, joinToken, adminToken, offlineAfter).Handler()))
}

func defaultDataDir() string {
	if v := os.Getenv("POCKETGRID_DATA_DIR"); v != "" {
		return v
	}
	return ".pocketgrid"
}
