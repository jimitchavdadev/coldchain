package store

import (
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
)

var (
	ErrNotFound = errors.New("shipment not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid input")
)

const maxHistoryEntries = 5000

type ColdChainStore struct {
	mu        sync.RWMutex
	stateFile string
	shipments map[string]domain.Shipment
	telemetry []domain.TelemetryPoint
	handovers []domain.CustodyHandover
}

func NewSeededStore(stateFile ...string) *ColdChainStore {
	path := ""
	if len(stateFile) > 0 {
		path = stateFile[0]
	}
	if path != "" {
		if loaded, ok := loadFromFile(path); ok {
			loaded.stateFile = path
			return loaded
		}
	}
	now := time.Now().UTC()
	s := &ColdChainStore{
		stateFile: path,
		shipments: map[string]domain.Shipment{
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
		},
		telemetry: []domain.TelemetryPoint{
			{RecordedAt: now.Add(-15 * time.Minute), ShipmentID: "SHP-101", TempC: 2.1, Humidity: 88, Excursion: false},
			{RecordedAt: now.Add(-10 * time.Minute), ShipmentID: "SHP-102", TempC: 4.3, Humidity: 82, Excursion: true},
		},
		handovers: []domain.CustodyHandover{
			{HandedOverAt: now.Add(-4 * time.Hour), ShipmentID: "SHP-101", FromParty: "Salinas Packhouse", ToParty: "ColdHaul Fleet #4", Condition: "sealed_ok", EvidenceNote: "Pre-cooled to 1.8C"},
		},
	}
	s.persistLocked()
	return s
}

func (s *ColdChainStore) ListShipments() []domain.Shipment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Shipment, 0, len(s.shipments))
	for _, sh := range s.shipments {
		out = append(out, sh)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *ColdChainStore) CreateShipment(sh domain.Shipment) (domain.Shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh.ID = strings.TrimSpace(sh.ID)
	if sh.ID == "" || strings.TrimSpace(sh.Cargo) == "" || strings.TrimSpace(sh.Origin) == "" || strings.TrimSpace(sh.Destination) == "" || strings.TrimSpace(sh.Custodian) == "" {
		return domain.Shipment{}, ErrInvalid
	}
	if sh.MinTempC >= sh.MaxTempC || sh.MinTempC < -80 || sh.MaxTempC > 80 {
		return domain.Shipment{}, ErrInvalid
	}
	if _, exists := s.shipments[sh.ID]; exists {
		return domain.Shipment{}, ErrConflict
	}
	sh.UpdatedAt = time.Now().UTC()
	sh.ExcursionMins = 0
	if sh.CurrentTempC < sh.MinTempC || sh.CurrentTempC > sh.MaxTempC {
		sh.Status = "excursion_alert"
		sh.SpoilageRisk = "medium"
		sh.ExcursionMins = 5
	} else {
		sh.Status = "in_transit"
		sh.SpoilageRisk = "low"
	}
	s.shipments[sh.ID] = sh
	s.persistLocked()
	return sh, nil
}

func (s *ColdChainStore) RecordTelemetry(pt domain.TelemetryPoint) (domain.Shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, ok := s.shipments[pt.ShipmentID]
	if !ok {
		return domain.Shipment{}, ErrNotFound
	}
	if pt.RecordedAt.IsZero() {
		pt.RecordedAt = time.Now().UTC()
	}
	pt.Excursion = pt.TempC < sh.MinTempC || pt.TempC > sh.MaxTempC
	s.telemetry = appendCapped(s.telemetry, pt)

	elapsedMins := pt.DurationMins
	if elapsedMins <= 0 {
		diff := int(math.Round(pt.RecordedAt.Sub(sh.UpdatedAt).Minutes()))
		if diff > 0 {
			elapsedMins = diff
		} else {
			elapsedMins = 5
		}
	}
	sh.CurrentTempC = pt.TempC
	sh.UpdatedAt = pt.RecordedAt
	if pt.Excursion {
		sh.ExcursionMins += elapsedMins
		sh.Status = "excursion_alert"
	} else {
		sh.Status = "in_transit"
	}
	sh.SpoilageRisk = classifyRisk(sh.ExcursionMins)
	s.shipments[pt.ShipmentID] = sh
	s.persistLocked()
	return sh, nil
}

func (s *ColdChainStore) RecordHandover(h domain.CustodyHandover) (domain.Shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, ok := s.shipments[h.ShipmentID]
	if !ok {
		return domain.Shipment{}, ErrNotFound
	}
	if !strings.EqualFold(strings.TrimSpace(h.FromParty), strings.TrimSpace(sh.Custodian)) {
		return domain.Shipment{}, ErrConflict
	}
	if strings.EqualFold(strings.TrimSpace(h.ToParty), strings.TrimSpace(sh.Custodian)) {
		return domain.Shipment{}, ErrInvalid
	}
	if h.HandedOverAt.IsZero() {
		h.HandedOverAt = time.Now().UTC()
	}
	h.FromParty = sh.Custodian
	h.ToParty = strings.TrimSpace(h.ToParty)
	s.handovers = appendCapped(s.handovers, h)
	sh.Custodian = h.ToParty
	sh.UpdatedAt = h.HandedOverAt
	s.shipments[h.ShipmentID] = sh
	s.persistLocked()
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
