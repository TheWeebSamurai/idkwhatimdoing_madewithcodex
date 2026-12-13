package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/theweebsamurai/pocketgrid/internal/agent"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "enroll":
		enroll(os.Args[2:])
	case "run":
		run(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func enroll(args []string) {
	fs := flag.NewFlagSet("enroll", flag.ExitOnError)
	var controllerURL, joinToken, name, config, labels string
	fs.StringVar(&controllerURL, "controller", "", "controller URL, e.g. http://100.x.y.z:8787")
	fs.StringVar(&joinToken, "join-token", "", "controller enrollment token")
	fs.StringVar(&name, "name", "", "friendly node name")
	fs.StringVar(&config, "config", defaultConfig(), "agent config path")
	fs.StringVar(&labels, "labels", "", "comma-separated key=value labels")
	_ = fs.Parse(args)
	if controllerURL == "" || joinToken == "" || name == "" {
		log.Fatal("-controller, -join-token, and -name are required")
	}
	c, err := agent.Enroll(controllerURL, joinToken, name, parseLabels(labels), config)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Enrolled %s as %s; config saved to %s\n", c.Name, c.NodeID, config)
}

func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var config string
	var once bool
	fs.StringVar(&config, "config", defaultConfig(), "agent config path")
	fs.BoolVar(&once, "once", false, "send exactly one heartbeat")
	_ = fs.Parse(args)
	if err := agent.Run(config, once); err != nil {
		log.Fatal(err)
	}
}

func parseLabels(raw string) map[string]string {
	out := map[string]string{}
	for _, item := range strings.Split(raw, ",") {
		k, v, ok := strings.Cut(item, "=")
		if ok && strings.TrimSpace(k) != "" {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}
func defaultConfig() string {
	if h := os.Getenv("HOME"); h != "" {
		return h + "/.config/pocketgrid/agent.json"
	}
	return "agent.json"
}
func usage() { fmt.Fprintln(os.Stderr, "Usage: pocket-agent enroll|run [flags]") }
