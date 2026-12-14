// Command revenue serves an authenticated, read-only Speke tab endpoint.
package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"

	"github.com/getspeke/plugins/tab"
	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("REVENUE_DATABASE_URL")
	if dsn == "" {
		log.Fatal("REVENUE_DATABASE_URL is required")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(4)
	handler, err := newHandler(os.Getenv("REVENUE_TOKEN"), db)
	if err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("REVENUE_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr: addr, Handler: handler,
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      8 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Fatal(server.ListenAndServe())
}

func newHandler(token string, db *sql.DB) (http.Handler, error) {
	if !regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`).MatchString(token) {
		return nil, errors.New("set REVENUE_TOKEN to a random 32–128 character base64url or hex value")
	}
	m, err := tab.Parse(tab.StarterManifest())
	if err != nil {
		return nil, err
	}
	expected := sha256.Sum256([]byte("Bearer " + token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path != "/revenue" {
			http.NotFound(w, r)
			return
		}
		supplied := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		if len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare(expected[:], supplied[:]) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		q, err := url.ParseQuery(r.URL.RawQuery)
		period := q.Get("period")
		if err != nil || len(q) != 1 || len(q["period"]) != 1 || !m.ValidPeriod(period) {
			http.Error(w, "invalid period", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		report, err := revenue(ctx, db, period)
		if err != nil {
			http.Error(w, "data unavailable", http.StatusServiceUnavailable)
			return
		}
		data, err := json.Marshal(report)
		if err == nil {
			_, err = m.DecodeResponse(data, period)
		}
		if err != nil {
			http.Error(w, "invalid report", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}), nil
}
