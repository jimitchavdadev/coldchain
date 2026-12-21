package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
	"github.com/jimitchavdadev/coldchain/backend/internal/store"
)

type Server struct {
	Store *store.ColdChainStore
}

type telemetryRequest struct {
	RecordedAt   time.Time `json:"recorded_at"`
	ShipmentID   string    `json:"shipment_id"`
	TempC        *float64  `json:"temp_c"`
	Humidity     *float64  `json:"humidity_pct"`
	DurationMins int       `json:"duration_mins,omitempty"`
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "coldchain"})
	})
	mux.HandleFunc("GET /api/v1/shipments", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.Store.ListShipments())
	})
	mux.HandleFunc("POST /api/v1/shipments", s.handleCreateShipment)
	mux.HandleFunc("POST /api/v1/telemetry", s.handleTelemetry)
	mux.HandleFunc("GET /api/v1/telemetry", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.Store.ListTelemetry(r.URL.Query().Get("shipment_id")))
	})
	mux.HandleFunc("POST /api/v1/handovers", s.handleHandover)
	mux.HandleFunc("GET /api/v1/handovers", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.Store.ListHandovers(r.URL.Query().Get("shipment_id")))
	})
	return withCORS(mux)
}

func (s *Server) handleCreateShipment(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var sh domain.Shipment
	if err := json.NewDecoder(r.Body).Decode(&sh); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "malformed JSON payload"})
		return
	}
	created, err := s.Store.CreateShipment(sh)
	if err != nil {
		writeStoreError(w, err, "invalid shipment payload or bounds")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req telemetryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "malformed JSON payload"})
		return
	}
	if strings.TrimSpace(req.ShipmentID) == "" || req.TempC == nil || *req.TempC < -80 || *req.TempC > 80 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "shipment_id and temp_c (-80..80) are required"})
		return
	}
	hum := 85.0
	if req.Humidity != nil {
		if *req.Humidity < 0 || *req.Humidity > 100 {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "humidity_pct must be between 0 and 100"})
			return
		}
		hum = *req.Humidity
	}
	sh, err := s.Store.RecordTelemetry(domain.TelemetryPoint{
		RecordedAt:   req.RecordedAt,
		ShipmentID:   strings.TrimSpace(req.ShipmentID),
		TempC:        *req.TempC,
		Humidity:     hum,
		DurationMins: req.DurationMins,
	})
	if err != nil {
		writeStoreError(w, err, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func (s *Server) handleHandover(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var h domain.CustodyHandover
	if err := json.NewDecoder(r.Body).Decode(&h); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "malformed JSON payload"})
		return
	}
	if strings.TrimSpace(h.ShipmentID) == "" || strings.TrimSpace(h.FromParty) == "" || strings.TrimSpace(h.ToParty) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "shipment_id, from_party, and to_party are required"})
		return
	}
	sh, err := s.Store.RecordHandover(h)
	if err != nil {
		writeStoreError(w, err, "custody handover conflicts with current custodian or target")
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func writeStoreError(w http.ResponseWriter, err error, conflictDetail string) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": err.Error()})
	case errors.Is(err, store.ErrConflict):
		writeJSON(w, http.StatusConflict, map[string]string{"detail": conflictDetail})
	default:
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": conflictDetail})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func withCORS(next http.Handler) http.Handler {
	allowedRaw := os.Getenv("CORS_ORIGINS")
	if allowedRaw == "" {
		allowedRaw = "http://localhost:5105,http://127.0.0.1:5105"
	}
	allowed := strings.Split(allowedRaw, ",")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		for _, candidate := range allowed {
			if strings.TrimSpace(candidate) == origin && origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				break
			}
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
