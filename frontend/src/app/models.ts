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
}

export function classifySpoilageRisk(excursionMins: number): "low" | "medium" | "high" {
  if (excursionMins >= 20) return "high";
  if (excursionMins > 0) return "medium";
  return "low";
}
