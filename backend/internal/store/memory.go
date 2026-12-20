package store

import (
	"fmt"
	"sync"
	"time"

	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
)

type ColdChainStore struct {
	mu        sync.RWMutex
	shipments map[string]domain.Shipment
	telemetry []domain.TelemetryPoint
	handovers []domain.CustodyHandover
}

func NewSeededStore() *ColdChainStore {
	now := time.Now().UTC()
	shipments := map[string]domain.Shipment{
		"SHP-101": {
			ID: "SHP-101", Cargo: "Fresh Strawberries", Origin: "Salinas, CA", Destination: "Seattle, WA",
			MinTempC: 0.5, MaxTempC: 3.5, CurrentTempC: 2.1, Custodian: "ColdHaul Fleet #4",
			Status: "in_transit", SpoilageRisk: "low", ExcursionMins: 0, UpdatedAt: now,
		},
		"SHP-102": {
			ID: "SHP-102", Cargo: "Atlantic Salmon", Origin: "Portland, ME", Destination: "Boston, MA",
			MinTempC: -1.0, MaxTempC: 2.0, CurrentTempC: 4.3, Custodian: "HarborCold Logistics",
			Status: "excursion_alert", SpoilageRisk: "high", ExcursionMins: 25, UpdatedAt: now,
		},
	}
	return &ColdChainStore{
		shipments: shipments,
		telemetry: []domain.TelemetryPoint{
			{RecordedAt: now.Add(-15 * time.Minute), ShipmentID: "SHP-101", TempC: 2.1, Humidity: 88, Excursion: false},
			{RecordedAt: now.Add(-10 * time.Minute), ShipmentID: "SHP-102", TempC: 4.3, Humidity: 82, Excursion: true},
		},
		handovers: []domain.CustodyHandover{
			{HandedOverAt: now.Add(-4 * time.Hour), ShipmentID: "SHP-101", FromParty: "Salinas Packhouse", ToParty: "ColdHaul Fleet #4", Condition: "sealed_ok", EvidenceNote: "Pre-cooled to 1.8C"},
		},
	}
}

func (s *ColdChainStore) ListShipments() []domain.Shipment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Shipment, 0, len(s.shipments))
	for _, sh := range s.shipments {
		out = append(out, sh)
	}
	return out
}

func (s *ColdChainStore) RecordTelemetry(pt domain.TelemetryPoint) (domain.Shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, ok := s.shipments[pt.ShipmentID]
	if !ok {
		return domain.Shipment{}, fmt.Errorf("shipment not found")
	}
	if pt.RecordedAt.IsZero() {
		pt.RecordedAt = time.Now().UTC()
	}
	pt.Excursion = pt.TempC < sh.MinTempC || pt.TempC > sh.MaxTempC
	s.telemetry = append(s.telemetry, pt)

	sh.CurrentTempC = pt.TempC
	sh.UpdatedAt = pt.RecordedAt
	if pt.Excursion {
		sh.ExcursionMins += 5
		sh.Status = "excursion_alert"
		if sh.ExcursionMins >= 20 {
			sh.SpoilageRisk = "high"
		} else {
			sh.SpoilageRisk = "medium"
		}
	} else if sh.ExcursionMins == 0 {
		sh.Status = "in_transit"
		sh.SpoilageRisk = "low"
	}
	s.shipments[pt.ShipmentID] = sh
	return sh, nil
}

func (s *ColdChainStore) RecordHandover(h domain.CustodyHandover) (domain.Shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, ok := s.shipments[h.ShipmentID]
	if !ok {
		return domain.Shipment{}, fmt.Errorf("shipment not found")
	}
	if h.HandedOverAt.IsZero() {
		h.HandedOverAt = time.Now().UTC()
	}
	s.handovers = append(s.handovers, h)
	sh.Custodian = h.ToParty
	sh.UpdatedAt = h.HandedOverAt
	s.shipments[h.ShipmentID] = sh
	return sh, nil
}

func (s *ColdChainStore) ListTelemetry(shipmentID string) []domain.TelemetryPoint {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.TelemetryPoint{}
	for _, t := range s.telemetry {
		if shipmentID == "" || t.ShipmentID == shipmentID {
			out = append(out, t)
		}
	}
	return out
}

func (s *ColdChainStore) ListHandovers(shipmentID string) []domain.CustodyHandover {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.CustodyHandover{}
	for _, h := range s.handovers {
		if shipmentID == "" || h.ShipmentID == shipmentID {
			out = append(out, h)
		}
	}
	return out
}
