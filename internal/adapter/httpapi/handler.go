package httpapi

import (
	"encoding/json"
	"github.com/stayfatal/Networking_Agent_Layer/internal/domain"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type Processor interface{ Process(domain.Request) }

func New(processor Processor) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/process", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			respond(w, 405, map[string]string{"code": "error", "message": "method not allowed"})
			return
		}
		defer r.Body.Close()
		var req domain.Request
		if json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&req) != nil || req.Validate() != nil {
			respond(w, 400, map[string]string{"code": "error", "message": "invalid request"})
			return
		}
		go processor.Process(req)
		respond(w, 202, map[string]string{"request_id": req.RequestID, "status": "accepted"})
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	return logRequests(mux)
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// statusWriter records the response status while preserving the original body.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		slog.Info("incoming HTTP request", "remote", r.RemoteAddr, "method", r.Method, "path", r.URL.Path, "status", sw.status, "duration", time.Since(start))
	})
}
