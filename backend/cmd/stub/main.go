// Stub server used to prove the DNS -> Caddy -> Go path. Not the real backend.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

// version is set at build time: -ldflags "-X main.version=api-vX.Y.Z".
var version = "dev"

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(version))
	})

	mux.HandleFunc("GET /echo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"msg": r.URL.Query().Get("msg")})
	})

	log.Printf("starting version=%s listening on %s", version, addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
