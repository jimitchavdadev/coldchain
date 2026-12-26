export interface Shipment {
  id: string;
  cargo: string;
  origin: string;
  destination: string;
  min_temp_c: number;
  max_temp_c: number;
  current_temp_c: number;
  custodian: string;
  status: string;
  spoilage_risk: string;
  excursion_mins: number;
  updated_at?: string;
}

export interface TelemetryPoint {
  recorded_at: string;
  shipment_id: string;
  temp_c: number;
  humidity_pct: number;
  duration_mins?: number;
  excursion: boolean;
}

export interface CustodyHandover {
  handed_over_at: string;
  shipment_id: string;
  from_party: string;
  to_party: string;
  condition: string;
  evidence_note: string;
}

export function classifySpoilageRisk(excursionMins: number): "low" | "medium" | "high" {
  if (excursionMins >= 20) return "high";
  if (excursionMins > 0) return "medium";
  return "low";
}
