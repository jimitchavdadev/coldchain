package domain

import "time"

type Shipment struct {
	ID            string    `json:"id"`
	Cargo         string    `json:"cargo"`
	Origin        string    `json:"origin"`
	Destination   string    `json:"destination"`
	MinTempC      float64   `json:"min_temp_c"`
	MaxTempC      float64   `json:"max_temp_c"`
	CurrentTempC  float64   `json:"current_temp_c"`
	Custodian     string    `json:"custodian"`
	Status        string    `json:"status"`
	SpoilageRisk  string    `json:"spoilage_risk"`
	ExcursionMins int       `json:"excursion_mins"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TelemetryPoint struct {
	RecordedAt   time.Time `json:"recorded_at"`
	ShipmentID   string    `json:"shipment_id"`
	TempC        float64   `json:"temp_c"`
	Humidity     float64   `json:"humidity_pct"`
	DurationMins int       `json:"duration_mins,omitempty"`
	Excursion    bool      `json:"excursion"`
}

type CustodyHandover struct {
	HandedOverAt time.Time `json:"handed_over_at"`
	ShipmentID   string    `json:"shipment_id"`
	FromParty    string    `json:"from_party"`
	ToParty      string    `json:"to_party"`
	Condition    string    `json:"condition"`
	EvidenceNote string    `json:"evidence_note"`
}
