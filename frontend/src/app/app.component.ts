import { CommonModule } from "@angular/common";
import { ChangeDetectorRef, Component, OnDestroy, OnInit, inject } from "@angular/core";
import { BehaviorSubject, Subscription, interval, merge, switchMap, tap } from "rxjs";
import template from "./app.component.html?raw";
import {
  createShipment,
  fetchHandovers,
  fetchShipments,
  fetchTelemetry,
  postHandover,
  postTelemetry,
} from "./api.service";
import type { CustodyHandover, Shipment, TelemetryPoint } from "./models";

@Component({
  selector: "app-root",
  standalone: true,
  imports: [CommonModule],
  template,
})
export class AppComponent implements OnInit, OnDestroy {
  shipments: Shipment[] = [];
  telemetryLog: TelemetryPoint[] = [];
  handoverLog: CustodyHandover[] = [];
  selectedId = "";
  loading = false;
  busy = false;
  error = "";
  statusMsg = "";

  tempC = "2.4";
  humidityPct = "85";
  durationMins = "10";
  fromParty = "";
  toParty = "";
  condition = "sealed_ok";
  evidenceNote = "";

  newId = "";
  newCargo = "";
  newOrigin = "Watsonville, CA";
  newDest = "Portland, OR";
  newCustodian = "Pacific Reefer #2";
  newMin = "0.5";
  newMax = "4.0";
  newCur = "2.0";

  private cdr = inject(ChangeDetectorRef);
  private refresh$ = new BehaviorSubject<void>(undefined);
  private sub?: Subscription;

  ngOnInit(): void {
    this.sub = merge(this.refresh$, interval(15000))
      .pipe(
        tap(() => {
          this.loading = true;
        }),
        switchMap(() =>
          fetchShipments().catch((err: unknown) => {
            this.error = err instanceof Error ? err.message : "Failed to load shipments";
            return null;
          }),
        ),
      )
      .subscribe((data) => {
        this.loading = false;
        if (!data) return;
        this.error = "";
        this.shipments = data;
        if (!this.selectedId && data.length > 0) {
          this.selectShipment(data[0].id);
        } else if (this.selectedId) {
          const cur = data.find((s) => s.id === this.selectedId);
          if (cur) this.fromParty = cur.custodian;
          void this.loadLogs(this.selectedId);
        }
      });
  }

  ngOnDestroy(): void {
    this.sub?.unsubscribe();
  }

  refresh(): void {
    this.refresh$.next();
  }

  selectShipment(id: string): void {
    this.selectedId = id;
    const match = this.shipments.find((s) => s.id === id);
    if (match) this.fromParty = match.custodian;
    void this.loadLogs(id);
  }

  private async loadLogs(id: string): Promise<void> {
    try {
      const [tel, hand] = await Promise.all([fetchTelemetry(id), fetchHandovers(id)]);
      this.telemetryLog = tel;
      this.handoverLog = hand;
    } catch (err) {
      this.error = err instanceof Error ? err.message : "Failed to load shipment logs";
    } finally {
      this.cdr.detectChanges();
    }
  }

  async submitTelemetry(e: Event): Promise<void> {
    e.preventDefault();
    this.error = "";
    this.statusMsg = "";
    this.busy = true;
    try {
      const updated = await postTelemetry({
        shipment_id: this.selectedId,
        temp_c: Number(this.tempC),
        humidity_pct: Number(this.humidityPct),
        duration_mins: Number(this.durationMins),
      });
      this.statusMsg = `Telemetry logged for ${updated.id}: ${updated.current_temp_c}°C (${updated.status})`;
      this.refresh();
    } catch (err) {
      this.error = err instanceof Error ? err.message : "Telemetry failed";
    } finally {
      this.busy = false;
      this.cdr.detectChanges();
    }
  }

  async submitHandover(e: Event): Promise<void> {
    e.preventDefault();
    this.error = "";
    this.statusMsg = "";
    this.busy = true;
    try {
      const updated = await postHandover({
        shipment_id: this.selectedId,
        from_party: this.fromParty,
        to_party: this.toParty,
        condition: this.condition,
        evidence_note: this.evidenceNote,
      });
      this.toParty = "";
      this.evidenceNote = "";
      this.statusMsg = `Custody transferred for ${updated.id} to ${updated.custodian}`;
      this.refresh();
    } catch (err) {
      this.error = err instanceof Error ? err.message : "Handover failed";
    } finally {
      this.busy = false;
      this.cdr.detectChanges();
    }
  }

  async submitShipment(e: Event): Promise<void> {
    e.preventDefault();
    this.error = "";
    this.statusMsg = "";
    this.busy = true;
    try {
      const created = await createShipment({
        id: this.newId,
        cargo: this.newCargo,
        origin: this.newOrigin,
        destination: this.newDest,
        custodian: this.newCustodian,
        min_temp_c: Number(this.newMin),
        max_temp_c: Number(this.newMax),
        current_temp_c: Number(this.newCur),
      });
      this.newId = "";
      this.newCargo = "";
      this.selectedId = created.id;
      this.statusMsg = `Registered shipment ${created.id}`;
      this.refresh();
    } catch (err) {
      this.error = err instanceof Error ? err.message : "Shipment registration failed";
    } finally {
      this.busy = false;
      this.cdr.detectChanges();
    }
  }
}
