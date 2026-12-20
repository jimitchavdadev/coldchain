package api

import (
	"encoding/json"
	"net/http"

	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
	"github.com/jimitchavdadev/coldchain/backend/internal/store"
)

type Server struct {
	Store *store.ColdChainStore
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "coldchain"})
	})
	mux.HandleFunc("GET /api/v1/shipments", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.Store.ListShipments())
	})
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

func (s *Server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	var pt domain.TelemetryPoint
	if err := json.NewDecoder(r.Body).Decode(&pt); err != nil || pt.ShipmentID == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "invalid telemetry payload"})
		return
	}
	sh, err := s.Store.RecordTelemetry(pt)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func (s *Server) handleHandover(w http.ResponseWriter, r *http.Request) {
	var h domain.CustodyHandover
	if err := json.NewDecoder(r.Body).Decode(&h); err != nil || h.ShipmentID == "" || h.ToParty == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "invalid handover payload"})
		return
	}
	sh, err := s.Store.RecordHandover(h)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
