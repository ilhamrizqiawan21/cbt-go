package httpx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecover_Panic500(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	h := RequestLog(log, Recover(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("ledakan internal")
	})))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/halaman", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status harus 500, dapat %d", rec.Code)
	}
	if !strings.Contains(buf.String(), "ledakan internal") {
		t.Fatalf("log harus mencatat nilai panic: %s", buf.String())
	}
}

func TestRecover_ServerTetapHidup(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	h := Recover(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			panic("boom")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hidup"))
	}))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if rec1.Code != http.StatusInternalServerError {
		t.Fatalf("request 1 harus 500, dapat %d", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if rec2.Code != http.StatusOK || rec2.Body.String() != "hidup" {
		t.Fatalf("request 2 harus 200 'hidup', dapat %d %q", rec2.Code, rec2.Body.String())
	}
}

func TestRecover_TanpaDetailKeKlien(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	h := Recover(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("rahasia_dsn_mysql_123")
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/umum", nil))

	if strings.Contains(rec.Body.String(), "rahasia_dsn_mysql_123") {
		t.Fatalf("body tidak boleh memuat nilai panic: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "goroutine") {
		t.Fatalf("body tidak boleh memuat stack trace: %s", rec.Body.String())
	}
}

func TestRecover_APIJSON(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	h := Recover(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("gagal di api")
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/soal", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status harus 500, dapat %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type harus application/json, dapat %q", ct)
	}
	var body struct {
		Error struct {
			Kode  string `json:"kode"`
			Pesan string `json:"pesan"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body bukan JSON sah: %v (%s)", err, rec.Body.String())
	}
	if body.Error.Kode != KodeInternal {
		t.Fatalf("kode harus %q, dapat %q", KodeInternal, body.Error.Kode)
	}
	if strings.Contains(rec.Body.String(), "gagal di api") {
		t.Fatalf("body API membocorkan panic: %s", rec.Body.String())
	}
}

func TestRecover_ErrAbortHandlerDiteruskan(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	h := Recover(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	defer func() {
		v := recover()
		if v != http.ErrAbortHandler {
			t.Fatalf("http.ErrAbortHandler harus diteruskan, dapat %v", v)
		}
	}()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/abort", nil))
	t.Fatal("seharusnya panic ulang")
}
