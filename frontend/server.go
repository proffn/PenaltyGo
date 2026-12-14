package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	backendURL := os.Getenv("PENALTY_BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://127.0.0.1:8080"
	}
	backend, err := url.Parse(backendURL)
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(backend)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "Игровой сервер недоступен", http.StatusBadGateway)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", proxy))
	mux.Handle("/", http.FileServer(http.Dir("public")))
	addr := os.Getenv("PENALTY_FRONTEND_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("PenaltyGo: HTTP listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
