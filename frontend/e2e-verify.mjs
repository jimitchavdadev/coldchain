import { chromium } from "/home/zoro/Roger/Projects/All-Stack/Agriculture/harvestpredict/frontend/node_modules/playwright/index.mjs";

const executablePath = process.env.PLAYWRIGHT_CHROMIUM_PATH || "/usr/bin/chromium";
const browser = await chromium.launch({ executablePath, headless: true, args: ["--disable-gpu"] });
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });

const consoleErrors = [];
const pageErrors = [];
page.on("console", (m) => { if (m.type() === "error") consoleErrors.push(m.text()); });
page.on("pageerror", (e) => pageErrors.push(e.message));

await page.goto("http://127.0.0.1:5105", { waitUntil: "networkidle" });
await page.getByRole("heading", { name: "ColdChain" }).waitFor();
await page.getByRole("button", { name: /SHP-101 — Fresh Strawberries/ }).waitFor();

// Register a new shipment via UI
await page.getByLabel("Shipment ID").fill("SHP-103");
await page.getByLabel("Cargo").fill("Organic Blueberries");
await page.getByRole("button", { name: "Create Shipment" }).click();
await page.getByText("Registered shipment SHP-103").waitFor();
await page.getByRole("button", { name: /SHP-103 — Organic Blueberries/ }).waitFor();

// Trigger excursion telemetry on SHP-103
await page.getByLabel("Temperature (°C)").fill("8.5");
await page.getByLabel("Interval Duration (mins)").fill("25");
await page.getByRole("button", { name: "Submit Telemetry" }).click();
await page.getByText("Telemetry logged for SHP-103: 8.5°C (excursion_alert)").waitFor();

// Perform custody handover
await page.getByLabel("To Party").fill("Portland Cold Terminal");
await page.getByLabel("Evidence Note").fill("Seal verified on dock 4");
await page.getByRole("button", { name: "Transfer Custody" }).click();
await page.getByText("Custody transferred for SHP-103 to Portland Cold Terminal").waitFor();

// Reload and verify backend JSON persistence survives page reload
await page.reload({ waitUntil: "networkidle" });
await page.getByRole("button", { name: /SHP-103 — Organic Blueberries/ }).click();
await page.getByText("Portland Cold Terminal").first().waitFor();
await page.screenshot({ path: "../test-results/coldchain-desktop.png", fullPage: true });

// Invalid handover conflict check (wrong from_party)
await page.getByLabel("From Custodian").fill("Wrong Party");
await page.getByLabel("To Party").fill("Nowhere");
await page.getByRole("button", { name: "Transfer Custody" }).click();
await page.getByRole("alert").waitFor();

// Responsive checks
await page.setViewportSize({ width: 768, height: 1024 });
const tabOverflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
if (tabOverflow) throw new Error("Tablet horizontal overflow detected");

await page.setViewportSize({ width: 375, height: 812 });
await page.screenshot({ path: "../test-results/coldchain-mobile.png", fullPage: true });
const mobOverflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
if (mobOverflow) throw new Error("Mobile horizontal overflow detected");

await browser.close();
if (pageErrors.length > 0) throw new Error(`Page errors: ${pageErrors.join("; ")}`);
const unexpected = consoleErrors.filter((e) => !e.includes("409"));
if (unexpected.length > 0) throw new Error(`Console errors: ${unexpected.join("; ")}`);
console.log("ColdChain E2E PASSED");
