package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

func main() {
	key := os.Getenv("MIXPAY_SERVICE_KEY")
	if key == "" {
		key = "dev-exchange-gemini-key"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { write(w, map[string]string{"service": "mixpay-exchange-gemini"}) })
	mux.HandleFunc("/v1/transfers", func(w http.ResponseWriter, r *http.Request) {
		write(w, map[string]string{"status": "submitted", "externalRef": "GEM-" + strings.ToUpper(uuid.New().String()[:8]), "provider": "gemini"})
	})
	mux.HandleFunc("/v1/balances/", func(w http.ResponseWriter, r *http.Request) { write(w, []map[string]string{{"asset": "USD", "free": "50000"}}) })
	log.Fatal((&http.Server{Addr: ":8080", Handler: mw(key, mux), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}

func mw(k string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.Header.Get("X-MixPay-Service-Key") == k {
			h.ServeHTTP(w, r)
		} else {
			http.Error(w, "unauthorized", 401)
		}
	})
}
func write(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(v)
}
