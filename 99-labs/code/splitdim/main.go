package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"splitdim/pkg/api"
	"splitdim/pkg/db/kvstore"
	"splitdim/pkg/db/local"
)

var db api.DataLayer

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	defaultMode := os.Getenv("KVSTORE_MODE")
	if defaultMode == "" {
		defaultMode = "local"
	}
	defaultAddr := os.Getenv("KVSTORE_ADDR")
	if defaultAddr == "" {
		defaultAddr = "localhost:8081"
	}
	mode := flag.String("mode", defaultMode, "data layer (local or kvstore)")
	addr := flag.String("addr", defaultAddr, "key-value store address")
	flag.Parse()

	switch *mode {
	case "kvstore":
		log.Printf("Using the kvstore data layer at %s", *addr)
		db = kvstore.NewDataLayer(*addr)
	default:
		db = local.NewDataLayer()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "static/index.html")
	})
	mux.HandleFunc("/api/transfer", TransferHandler)
	mux.HandleFunc("/api/accounts", AccountListHandler)
	mux.HandleFunc("/api/clear", ClearHandler)
	mux.HandleFunc("/api/reset", ResetHandler)

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if allowMethod(w, r, http.MethodGet) {
			w.WriteHeader(http.StatusOK)
		}
	})

	signals, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &http.Server{Addr: ":8080", Handler: mux}
	serverErrors := make(chan error, 1)
	go func() {
		log.Println("Server listening on http://:8080")
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-signals.Done():
		stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Fatal(err)
		}
	}
}

// TransferHandler registers a transfer.
func TransferHandler(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}

	var transfer api.Transfer
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := json.Unmarshal(body, &transfer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("%s %s", r.Method, r.URL.Path)
	if err := db.Transfer(transfer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// AccountListHandler returns all registered accounts and balances.
func AccountListHandler(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	log.Printf("%s %s", r.Method, r.URL.Path)
	accounts, err := db.AccountList()
	writeJSON(w, accounts, err)
}

// ClearHandler returns suggested repayments without changing account balances.
func ClearHandler(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	log.Printf("%s %s", r.Method, r.URL.Path)
	transfers, err := db.Clear()
	writeJSON(w, transfers, err)
}

// ResetHandler removes all account balances.
func ResetHandler(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	log.Printf("%s %s", r.Method, r.URL.Path)
	if err := db.Reset(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func allowMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	w.WriteHeader(http.StatusMethodNotAllowed)
	return false
}

func writeJSON(w http.ResponseWriter, value any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(body); err != nil {
		log.Printf("write response: %s", err)
	}
}
