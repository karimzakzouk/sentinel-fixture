package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/karimzakzouk/sentinel-fixture/checkout"
)

var reqTotal atomic.Int64

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/stats", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, "{\"requests_total\":%d}\n", reqTotal.Load())
	})
	mux.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
		reqTotal.Add(1)
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("ERROR: panic in checkout.ApplyDiscount: %v\n%s", rec, string(debug.Stack()))
				http.Error(w, fmt.Sprintf("panic: %v", rec), http.StatusInternalServerError)
			}
		}()
		code := r.URL.Query().Get("coupon")
		total := checkout.ApplyDiscount(1000, code)
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "total=%d\n", total)
	})
	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("sentinel-fixture listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
