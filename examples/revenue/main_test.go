package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/getspeke/plugins/tab"
)

func testServer(t *testing.T, db *sql.DB) (string, string) {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	token := hex.EncodeToString(b)
	handler, err := newHandler(token, db)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	return s.URL + "/revenue", "Bearer " + token
}

func request(t *testing.T, method, target string, auth []string, status int) []byte {
	t.Helper()
	req, err := http.NewRequest(method, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header["Authorization"] = auth
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, tab.MaxResponseBytes+1))
	if err != nil || resp.StatusCode != status || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, expected %d, error %v", resp.StatusCode, status, err)
	}
	if status == 200 && resp.Header.Get("Content-Type") != "application/json" {
		t.Fatal("wrong content type")
	}
	return data
}

func TestRejectBeforeDatabase(t *testing.T) {
	if _, err := newHandler("", nil); err == nil {
		t.Fatal("accepted empty secret")
	}
	endpoint, auth := testServer(t, nil)
	valid := endpoint + "?period=7d"
	request(t, "GET", valid, nil, 401)
	request(t, "GET", valid, []string{"Bearer wrong"}, 401)
	request(t, "GET", valid, []string{auth, auth}, 401)
	request(t, "POST", valid, []string{auth}, 405)
	for _, query := range []string{"", "?period=1d", "?period=7d&period=7d", "?period=7d&other=1", "?period=7d&bad=%zz"} {
		request(t, "GET", endpoint+query, []string{auth}, 400)
	}
}

func TestPostgres(t *testing.T) {
	dsn := os.Getenv("REVENUE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("run ./demo.sh --test to start disposable PostgreSQL")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal("database configuration failed")
	}
	defer db.Close()
	var readonly bool
	if err := db.QueryRow(`SELECT current_setting('transaction_read_only')='on' AND NOT has_table_privilege('public.ledger','INSERT,UPDATE,DELETE,TRUNCATE')`).Scan(&readonly); err != nil || !readonly {
		t.Fatal("expected read-only role")
	}
	endpoint, auth := testServer(t, db)
	request(t, "GET", endpoint+"?period=7d", nil, 401)
	request(t, "GET", endpoint+"?period=7d", []string{"Bearer wrong"}, 401)
	m, err := tab.Parse(tab.StarterManifest())
	if err != nil {
		t.Fatal(err)
	}
	for period, days := range map[string]int{"7d": 7, "30d": 30} {
		body := request(t, "GET", endpoint+"?period="+period, []string{auth}, 200)
		r, err := m.DecodeResponse(body, period)
		if err != nil {
			t.Fatal(err)
		}
		daily, plans := r.Tables["daily"], r.Tables["plans"]
		if len(daily) != days {
			t.Fatalf("wrong day count for %s", period)
		}
		// The seed includes tomorrow. Derive the last day's amount from
		// the report date in case midnight UTC passed after seeding.
		var last float64
		if err := db.QueryRow(`SELECT 60 + (max(paid_on) - 1 - $1::date) FROM public.ledger`, daily[days-1][0]).Scan(&last); err != nil {
			t.Fatal(err)
		}
		want := float64(days)*last + float64(days*(days-1))/2
		if r.Metrics["total"] != want || r.Metrics["payments"] != float64(days*2) || math.Abs(r.Metrics["average"]-want/float64(days*2)) > 1e-9 {
			t.Fatalf("wrong metrics for %s: %v", period, r.Metrics)
		}
		if daily[0][1] != last+float64(days-1) || daily[days-1][1] != last {
			t.Fatalf("invalid daily series for %s", period)
		}
		if len(plans) != 2 || plans[0][0] != "Pro" || plans[1][2] != float64(days*15) || math.Abs(plans[1][3].(float64)-float64(days*15)/want) > 1e-9 {
			t.Fatalf("invalid breakdown for %s", period)
		}
	}
}
