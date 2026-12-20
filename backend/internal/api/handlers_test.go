package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jimitchavdadev/coldchain/backend/internal/api"
	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
	"github.com/jimitchavdadev/coldchain/backend/internal/store"
)

func TestColdChainExcursionAndHandover(t *testing.T) {
	srv := &api.Server{Store: store.NewSeededStore()}
	h := srv.Router()

	hot := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry", bytes.NewBufferString(`{"shipment_id":"SHP-101","temp_c":7.8,"humidity_pct":85}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, hot)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var sh domain.Shipment
	_ = json.NewDecoder(rec.Body).Decode(&sh)
	if sh.Status != "excursion_alert" || sh.ExcursionMins <= 0 {
		t.Fatalf("expected excursion_alert, got %+v", sh)
	}

	handover := httptest.NewRequest(http.MethodPost, "/api/v1/handovers", bytes.NewBufferString(`{"shipment_id":"SHP-101","from_party":"ColdHaul Fleet #4","to_party":"Seattle Cold Hub","condition":"alert_noted","evidence_note":"Door seal checked"}`))
	hRec := httptest.NewRecorder()
	h.ServeHTTP(hRec, handover)
	if hRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 handover, got %d", hRec.Code)
	}
}
