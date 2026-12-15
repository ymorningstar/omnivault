package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/studio-b12/gowebdav"
	"github.com/ymorningstar/omnivault/internal/server"
	"github.com/ymorningstar/omnivault/internal/storage"
	"github.com/ymorningstar/omnivault/internal/vault"
)

type backendConfig struct {
	Type      string `json:"type"`
	Name      string `json:"name"`
	Root      string `json:"root"`
	URL       string `json:"url"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Endpoint  string `json:"endpoint"`
	Bucket    string `json:"bucket"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
}

func main() {
	port := flag.Int("port", 8088, "HTTP port")
	data := flag.String("data", "data", "local shard directory")
	indexPath := flag.String("index", "data/index.json", "encrypted index metadata path")
	ui := flag.String("ui", "web/dist", "PWA directory")
	configPath := flag.String("config", "", "JSON backend config")
	flag.Parse()
	passphrase := os.Getenv("OMNIVAULT_PASSPHRASE")
	if passphrase == "" {
		log.Fatal("OMNIVAULT_PASSPHRASE is required")
	}
	pin := os.Getenv("OMNIVAULT_PIN")
	firstRunPath := filepath.Join(filepath.Dir(*indexPath), "first-run.json")
	if pin == "" {
		if saved, err := os.ReadFile(firstRunPath); err == nil {
			var state struct {
				PIN string `json:"pin"`
			}
			if json.Unmarshal(saved, &state) == nil && state.PIN != "" {
				pin = state.PIN
			}
		}
	}
	if pin == "" {
		pin = fmt.Sprintf("%06d", 100000+rand.Intn(900000))
		state := map[string]string{"pin": pin}
		raw, _ := json.MarshalIndent(state, "", "  ")
		_ = os.MkdirAll(filepath.Dir(firstRunPath), 0o750)
		_ = os.WriteFile(firstRunPath, raw, 0o600)
		log.Printf("FIRST RUN: generated vault PIN %s (saved to %s). Change it in your environment/config.", pin, firstRunPath)
	}
	drivers := []storage.Driver{storage.Local{Root: *data}}
	if *configPath != "" {
		raw, err := os.ReadFile(*configPath)
		if err != nil {
			log.Fatal(err)
		}
		var backends []backendConfig
		if err := json.Unmarshal(raw, &backends); err != nil {
			log.Fatal(err)
		}
		for _, b := range backends {
			switch b.Type {
			case "local":
				drivers = append(drivers, storage.Local{Root: b.Root})
			case "webdav":
				drivers = append(drivers, storage.WebDAV{Name_: b.Name, Client: gowebdav.NewClient(b.URL, b.Username, b.Password)})
			case "s3":
				client, err := storage.NewS3(b.Name, b.Endpoint, b.AccessKey, b.SecretKey, b.Bucket)
				if err != nil {
					log.Fatal(err)
				}
				drivers = append(drivers, client)
			default:
				log.Printf("unsupported backend %q (telegram MTProto is not compiled in)", b.Type)
			}
		}
	}
	service, err := vault.NewService(*indexPath, passphrase, drivers)
	if err != nil {
		log.Fatal(err)
	}
	app := &server.Server{Service: service, PIN: pin, Secret: os.Getenv("OMNIVAULT_SECRET"), UI: *ui}
	if app.Secret == "" {
		app.Secret = "change-me-local-secret"
	}
	fmt.Printf("omnivault %s on :%d · %d backends · data %s\n", "0.1.0", *port, len(drivers), filepath.Clean(*data))
	log.Fatal(http.ListenAndServe(fmt.Sprintf("0.0.0.0:%d", *port), app.Handler()))
}
