import { Component, OnInit } from "@angular/core";
import { CommonModule } from "@angular/common";
import { BehaviorSubject, switchMap } from "rxjs";
import type { Shipment } from "./models";

const API = "http://localhost:8106/api/v1";

@Component({
  selector: "app-root",
  standalone: true,
  imports: [CommonModule],
  template: `
    <main style="max-width:1120px;margin:0 auto;padding:1rem;font-family:Inter,system-ui,sans-serif">
      <header style="background:#0f172a;color:#fff;padding:1rem;border-radius:12px;margin-bottom:1rem">
        <strong>ColdChain</strong> | Perishable Goods Telemetry, Excursions & Custody Handovers
      </header>
      <section style="display:grid;gap:1rem;grid-template-columns:repeat(auto-fit,minmax(300px,1fr))">
        <article *ngFor="let s of shipments" style="background:#fff;border:1px solid #cbd5e1;border-radius:12px;padding:1rem">
          <strong>{{ s.id }} — {{ s.cargo }}</strong>
          <p>{{ s.origin }} → {{ s.destination }}</p>
          <p>Temp: <strong>{{ s.current_temp_c }}°C</strong> (Safe: {{ s.min_temp_c }}..{{ s.max_temp_c }}°C)</p>
          <p>Custodian: {{ s.custodian }} | Risk: <strong>{{ s.spoilage_risk }}</strong></p>
        </article>
      </section>
    </main>
  `,
})
export class AppComponent implements OnInit {
  shipments: Shipment[] = [];
  private refresh$ = new BehaviorSubject<void>(undefined);

  ngOnInit(): void {
    this.refresh$
      .pipe(switchMap(() => fetch(`${API}/shipments`).then((r) => r.json() as Promise<Shipment[]>)))
      .subscribe((data) => {
        this.shipments = data;
      });
  }
}
