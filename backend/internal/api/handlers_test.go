package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/jimitchavdadev/coldchain/backend/internal/api"
	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
	"github.com/jimitchavdadev/coldchain/backend/internal/store"
)

func TestColdChainEndpointsPersistenceAndValidation(t *testing.T) {
	stateFile := filepath.Join(t.TempDir(), "state.json")
	srv := &api.Server{Store: store.NewSeededStore(stateFile)}
	h := srv.Router()

	healthReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	healthRec := httptest.NewRecorder()
	h.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("expected 200 health, got %d", healthRec.Code)
	}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/shipments", bytes.NewBufferString(`{"id":"SHP-200","cargo":"Berries","origin":"Salinas","destination":"Denver","min_temp_c":0.5,"max_temp_c":4.0,"current_temp_c":2.0,"custodian":"Alpine Reefer"}`))
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 create shipment, got %d: %s", createRec.Code, createRec.Body.String())
	}

	dupRec := httptest.NewRecorder()
	h.ServeHTTP(dupRec, httptest.NewRequest(http.MethodPost, "/api/v1/shipments", bytes.NewBufferString(`{"id":"SHP-200","cargo":"Berries","origin":"Salinas","destination":"Denver","min_temp_c":0.5,"max_temp_c":4.0,"current_temp_c":2.0,"custodian":"Alpine Reefer"}`)))
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate shipment, got %d", dupRec.Code)
	}

	badTel := httptest.NewRecorder()
	h.ServeHTTP(badTel, httptest.NewRequest(http.MethodPost, "/api/v1/telemetry", bytes.NewBufferString(`{"shipment_id":"SHP-200"}`)))
	if badTel.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 missing temp_c, got %d", badTel.Code)
	}

	hot := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry", bytes.NewBufferString(`{"shipment_id":"SHP-200","temp_c":7.8,"humidity_pct":85,"duration_mins":22}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, hot)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var sh domain.Shipment
	if err := json.NewDecoder(rec.Body).Decode(&sh); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if sh.Status != "excursion_alert" || sh.ExcursionMins != 22 || sh.SpoilageRisk != "high" {
		t.Fatalf("unexpected telemetry result: %+v", sh)
	}

	wrongCustodian := httptest.NewRecorder()
	h.ServeHTTP(wrongCustodian, httptest.NewRequest(http.MethodPost, "/api/v1/handovers", bytes.NewBufferString(`{"shipment_id":"SHP-200","from_party":"Imposter","to_party":"Denver Hub"}`)))
	if wrongCustodian.Code != http.StatusConflict {
		t.Fatalf("expected 409 wrong custodian, got %d", wrongCustodian.Code)
	}

	handover := httptest.NewRequest(http.MethodPost, "/api/v1/handovers", bytes.NewBufferString(`{"shipment_id":"SHP-200","from_party":"Alpine Reefer","to_party":"Denver Hub","condition":"alert_noted","evidence_note":"Door seal checked"}`))
	hRec := httptest.NewRecorder()
	h.ServeHTTP(hRec, handover)
	if hRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 handover, got %d: %s", hRec.Code, hRec.Body.String())
	}
	var handed domain.Shipment
	_ = json.NewDecoder(hRec.Body).Decode(&handed)
	if handed.Custodian != "Denver Hub" {
		t.Fatalf("expected custodian Denver Hub, got %s", handed.Custodian)
	}

	reloaded := store.NewSeededStore(stateFile)
	if len(reloaded.ListHandovers("SHP-200")) != 1 || len(reloaded.ListTelemetry("SHP-200")) != 1 {
		t.Fatalf("expected persisted telemetry and handover across reload")
	}
}
