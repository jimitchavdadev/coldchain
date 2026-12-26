import type { CustodyHandover, Shipment, TelemetryPoint } from "./models";

const API = import.meta.env.VITE_API_BASE_URL || "http://127.0.0.1:8106/api/v1";

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API}${path}`, init);
  const body = await res.json().catch(() => null);
  if (!res.ok) {
    const detail = body && typeof body === "object" && "detail" in body ? String(body.detail) : `Request failed (${res.status})`;
    throw new Error(detail);
  }
  return body as T;
}

export const fetchShipments = (): Promise<Shipment[]> => requestJson<Shipment[]>("/shipments");

export const fetchTelemetry = (shipmentId: string): Promise<TelemetryPoint[]> =>
  requestJson<TelemetryPoint[]>(`/telemetry?shipment_id=${encodeURIComponent(shipmentId)}`);

export const fetchHandovers = (shipmentId: string): Promise<CustodyHandover[]> =>
  requestJson<CustodyHandover[]>(`/handovers?shipment_id=${encodeURIComponent(shipmentId)}`);

export const createShipment = (payload: {
  id: string;
  cargo: string;
  origin: string;
  destination: string;
  min_temp_c: number;
  max_temp_c: number;
  current_temp_c: number;
  custodian: string;
}): Promise<Shipment> =>
  requestJson<Shipment>("/shipments", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });

export const postTelemetry = (payload: {
  shipment_id: string;
  temp_c: number;
  humidity_pct: number;
  duration_mins: number;
}): Promise<Shipment> =>
  requestJson<Shipment>("/telemetry", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });

export const postHandover = (payload: {
  shipment_id: string;
  from_party: string;
  to_party: string;
  condition: string;
  evidence_note: string;
}): Promise<Shipment> =>
  requestJson<Shipment>("/handovers", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
