package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"hash"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const maxBody = 1 << 20

func routes(healthy bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		if !healthy {
			http.Error(w, "unhealthy", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("POST /hash/sha256", hashBody(sha256.New))
	mux.HandleFunc("POST /hash/md5", hashBody(md5.New))
	return mux
}

func hashBody(newHash func() hash.Hash) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		digest := newHash()
		if _, err := io.Copy(digest, http.MaxBytesReader(w, r.Body, maxBody)); err != nil {
			if _, tooLarge := err.(*http.MaxBytesError); tooLarge {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "unable to read request body", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"hash": hex.EncodeToString(digest.Sum(nil))})
	}
}

func main() {
	check := flag.Bool("healthcheck", false, "check the local HTTP endpoint")
	flag.Parse()
	if *check {
		client := &http.Client{Timeout: 2 * time.Second}
		res, err := client.Get("http://127.0.0.1:8080/health")
		if err != nil {
			log.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			log.Fatalf("healthcheck: HTTP %d", res.StatusCode)
		}
		return
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           routes(os.Getenv("DEMO_UNHEALTHY") != "1"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
