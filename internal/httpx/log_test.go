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

func TestLog_TidakMemuatRahasia(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	h := RequestLog(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/login?token=rahasia3", strings.NewReader("password=rahasia1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", "cbt_sesi=rahasia2")
	req.Header.Set("Authorization", "Bearer rahasia4")
	req.RemoteAddr = "192.168.1.10:54321"

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	out := buf.String()
	for _, rahasia := range []string{"rahasia1", "rahasia2", "rahasia3", "rahasia4", "password"} {
		if strings.Contains(out, rahasia) {
			t.Fatalf("log memuat rahasia %q: %s", rahasia, out)
		}
	}
	if !strings.Contains(out, `"/api/login"`) {
		t.Fatalf("path tidak tercatat dengan benar: %s", out)
	}
}

func TestLog_StatusDanDurasi(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	h := RequestLog(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/ujian", nil)
	req.RemoteAddr = "10.0.0.25:40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var entri map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entri); err != nil {
		t.Fatalf("log bukan JSON sah: %v (%s)", err, buf.String())
	}
	if entri["msg"] != "request" {
		t.Fatalf("msg harus 'request', dapat %v", entri["msg"])
	}
	if entri["metode"] != "POST" || entri["path"] != "/api/ujian" {
		t.Fatalf("metode/path salah: %v", entri)
	}
	if entri["status"] != float64(http.StatusCreated) {
		t.Fatalf("status harus 201, dapat %v", entri["status"])
	}
	if _, ok := entri["durasi_ms"]; !ok {
		t.Fatalf("durasi_ms tidak ada: %v", entri)
	}
	if entri["ip"] != "10.0.0.25" {
		t.Fatalf("ip harus 10.0.0.25, dapat %v", entri["ip"])
	}
	if id, _ := entri["id"].(string); id == "" {
		t.Fatalf("id tidak boleh kosong: %v", entri)
	}
}

func TestLog_RequestIDDiteruskan(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	var idDiHandler string
	h := RequestLog(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idDiHandler = RequestID(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-Id", "req-abc-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if idDiHandler != "req-abc-123" {
		t.Fatalf("RequestID di handler harus req-abc-123, dapat %q", idDiHandler)
	}
	if got := rec.Header().Get("X-Request-Id"); got != "req-abc-123" {
		t.Fatalf("header respons X-Request-Id harus req-abc-123, dapat %q", got)
	}
}

func TestLog_RequestIDTidakSahDiganti(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	var idDiHandler string
	h := RequestLog(log, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idDiHandler = RequestID(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-Id", "tidak sah!@#\nbaris2")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if idDiHandler == "" || idDiHandler == "tidak sah!@#\nbaris2" {
		t.Fatalf("RequestID tidak sah harus diganti acak, dapat %q", idDiHandler)
	}
	if len(idDiHandler) != 32 {
		t.Fatalf("RequestID acak harus 32 hex (16 byte), dapat %q", idDiHandler)
	}
	if got := rec.Header().Get("X-Request-Id"); got != idDiHandler {
		t.Fatalf("header respons harus sama dengan context: %q vs %q", got, idDiHandler)
	}
}
