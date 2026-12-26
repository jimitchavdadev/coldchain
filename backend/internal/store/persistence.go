package store

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/jimitchavdadev/coldchain/backend/internal/domain"
)

type persistedState struct {
	Shipments map[string]domain.Shipment `json:"shipments"`
	Telemetry []domain.TelemetryPoint    `json:"telemetry"`
	Handovers []domain.CustodyHandover   `json:"handovers"`
}

func classifyRisk(excursionMins int) string {
	if excursionMins >= 20 {
		return "high"
	}
	if excursionMins > 0 {
		return "medium"
	}
	return "low"
}

func appendCapped[T any](items []T, item T) []T {
	items = append(items, item)
	if len(items) > maxHistoryEntries {
		items = items[len(items)-maxHistoryEntries:]
	}
	return items
}

func (s *ColdChainStore) persistLocked() {
	if s.stateFile == "" {
		return
	}
	data, err := json.MarshalIndent(persistedState{
		Shipments: s.shipments,
		Telemetry: s.telemetry,
		Handovers: s.handovers,
	}, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.stateFile), 0o755)
	tmp := s.stateFile + ".tmp"
	if os.WriteFile(tmp, data, 0o600) == nil {
		_ = os.Rename(tmp, s.stateFile)
	}
}

func loadFromFile(path string) (*ColdChainStore, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var st persistedState
	if json.Unmarshal(raw, &st) != nil || len(st.Shipments) == 0 {
		return nil, false
	}
	return &ColdChainStore{shipments: st.Shipments, telemetry: st.Telemetry, handovers: st.Handovers}, true
}
