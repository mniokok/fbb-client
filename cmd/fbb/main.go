// Command fbb is the FBB client CLI.
//
// It reads a JSON config (server path + api key), builds a Tor-style
// circuit through the configured hops, and sends the payload.
package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/mniokok/FBB/src/fbbd"
)

type hopConfig struct {
	Address string `json:"address"`
	DHPub   string `json:"dhpub"` // hex-encoded 32-byte X25519 public key
}

type clientConfig struct {
	APIKey string      `json:"api_key"`
	Path   []hopConfig `json:"path"`
}

func main() {
	configPath := flag.String("config", "config.json", "path to the JSON config file")
	payload := flag.String("payload", "", "payload to send")
	flag.Parse()

	if *payload == "" {
		flag.Usage()
		os.Exit(2)
	}

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("fbb: %v", err)
	}
	if len(cfg.Path) == 0 {
		log.Fatalf("fbb: config path is empty")
	}

	hops := make([]fbbd.Hop, len(cfg.Path))
	for i, h := range cfg.Path {
		pub, err := hex.DecodeString(h.DHPub)
		if err != nil {
			log.Fatalf("fbb: hop %d: bad dhpub: %v", i, err)
		}
		next := ""
		if i < len(hops)-1 {
			next = cfg.Path[i+1].Address
		}
		hops[i] = fbbd.Hop{NextAddr: next, DHPub: pub}
	}

	entry := cfg.Path[0].Address
	if err := fbbd.SendClientPayload(entry, []byte(*payload), hops, cfg.APIKey); err != nil {
		log.Fatalf("fbb: %v", err)
	}
	fmt.Println("sent")
}

func loadConfig(path string) (*clientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg clientConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}