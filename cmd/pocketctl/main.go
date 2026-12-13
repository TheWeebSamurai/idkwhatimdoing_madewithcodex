package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/theweebsamurai/pocketgrid/internal/protocol"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "nodes":
		nodes(os.Args[2:])
	case "drain":
		drain(os.Args[2:])
	case "ready":
		ready(os.Args[2:])
	case "jobs":
		jobs(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}
func jobs(args []string) {
	if len(args) < 1 {
		log.Fatal("usage: pocketctl jobs apply FILE.json|list|logs JOB_OR_ALLOCATION_ID")
	}
	switch args[0] {
	case "apply":
		fs, u, t := baseFlags("jobs apply")
		_ = fs.Parse(args[1:])
		if fs.NArg() != 1 {
			log.Fatal("usage: pocketctl jobs apply FILE.json")
		}
		b, e := os.ReadFile(fs.Arg(0))
		if e != nil {
			log.Fatal(e)
		}
		fmt.Println(string(call(http.MethodPost, *u+"/v1/jobs", *t, b)))
	case "list":
		fs, u, t := baseFlags("jobs list")
		_ = fs.Parse(args[1:])
		fmt.Println(string(call(http.MethodGet, *u+"/v1/jobs", *t, nil)))
	case "logs":
		fs, u, t := baseFlags("jobs logs")
		_ = fs.Parse(args[1:])
		if fs.NArg() != 1 {
			log.Fatal("usage: pocketctl jobs logs ID")
		}
		fmt.Println(string(call(http.MethodGet, *u+"/v1/jobs/"+fs.Arg(0)+"/logs", *t, nil)))
	default:
		log.Fatal("unknown jobs command")
	}
}

func baseFlags(name string) (*flag.FlagSet, *string, *string) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	url := fs.String("controller", os.Getenv("POCKETGRID_CONTROLLER"), "controller URL")
	token := fs.String("token", os.Getenv("POCKETGRID_ADMIN_TOKEN"), "admin token")
	return fs, url, token
}
func nodes(args []string) {
	fs, controllerURL, token := baseFlags("nodes")
	_ = fs.Parse(args)
	body := call(http.MethodGet, *controllerURL+"/v1/nodes", *token, nil)
	var list []protocol.Node
	if err := json.Unmarshal(body, &list); err != nil {
		log.Fatal(err)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tID\tSTATE\tBATTERY\tWIFI\tLAST HEARTBEAT\tREASON")
	for _, n := range list {
		battery := "unknown"
		if n.Health.BatteryPct >= 0 {
			battery = fmt.Sprintf("%d%%", n.Health.BatteryPct)
		}
		age := time.Since(n.LastHeartbeat).Round(time.Second)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s ago\t%s\n", n.Name, n.ID, n.State, battery, n.Health.WiFiSSID, age, n.Health.Reason)
	}
	_ = w.Flush()
}
func drain(args []string) {
	fs, controllerURL, token := baseFlags("drain")
	reason := fs.String("reason", "operator requested drain", "why the node is being drained")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		log.Fatal("usage: pocketctl drain NODE_ID --reason ...")
	}
	body, _ := json.Marshal(protocol.DrainRequest{Reason: *reason})
	result := call(http.MethodPost, *controllerURL+"/v1/nodes/"+fs.Arg(0)+"/drain", *token, body)
	var n protocol.Node
	if err := json.Unmarshal(result, &n); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Draining %s (%s): %s\n", n.Name, n.ID, n.Health.Reason)
}
func ready(args []string) {
	fs, controllerURL, token := baseFlags("ready")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		log.Fatal("usage: pocketctl ready NODE_ID")
	}
	result := call(http.MethodPost, *controllerURL+"/v1/nodes/"+fs.Arg(0)+"/ready", *token, nil)
	var n protocol.Node
	if err := json.Unmarshal(result, &n); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Re-enabled %s (%s)\n", n.Name, n.ID)
}
func call(method, url, token string, body []byte) []byte {
	if url == "" || token == "" {
		log.Fatal("-controller and -token (or POCKETGRID_CONTROLLER and POCKETGRID_ADMIN_TOKEN) are required")
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("X-PocketGrid-Token", token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode/100 != 2 {
		log.Fatalf("controller returned %s: %s", resp.Status, strings.TrimSpace(string(out)))
	}
	return out
}
func usage() { fmt.Fprintln(os.Stderr, "Usage: pocketctl nodes|drain|ready|jobs [flags]") }
