# Motorius.app — MVP design (branded vehicle surface over Assetus)

**Date:** 2026-07-06
**Owner:** alex
**Status:** Approved for planning
**Scope:** The Motorius.app standalone Angular/Ionic app — a branded, vehicle-filtered surface over the existing `assetus` extension. Motorius-first (Yachtius applies the same pattern later).
**Related:** backstage `spec/ideas/motorius.md` + `spec/features/motorius/**`; `docs/architecture/vehicle-verticals.md`; the live landing at `motorius.app` (repo `sneat-co/motorius`, `landings/`).

## 1. Thesis

Motorius is **not a new extension**. `assetus` already models the entire vehicle-ownership cockpit; Motorius is a *brand + app shell + one new page* over it. This is the AnyMeter-over-`trackus` / composition pattern, and it honours the compose-not-fork mandate: a vehicle **is** an `assetus` asset, reached through the published `@sneat/extension-assetus-*` contract. No new domain model, no new service, no forked types, no backend change for the MVP.

## 2. Grounding — what Assetus already provides (verified 2026-07-06)

From `@sneat/extension-assetus-contract` / `-shared` / `-internal` (consumed as **source** in the assetus nx workspace):

- **Model** — `IAssetVehicleExtra`: make/model/`regNumber`/`vin`, engine (`engineType`/`engineFuel`/CC/kW/Nm), and the compliance dates `nctExpires`, `taxExpires`, `nextServiceDue`, `warrantyExpiresOn`. `AssetVehicleType` = car/motorcycle/van/truck/bus/boat/aircraft/helicopter. `IVehicleRecord` + `IAddVehicleRecordRequest` (fuel + mileage).
- **Service token `ASSET_SERVICE` (`IAssetService`)** — `watchAssets(spaceID)`, `watchAssetByID`, `createAsset`, `updateAsset`, `removeAsset`, `transferAsset`, `addVehicleRecord`, `getHistory`, and the read helpers: **`getRenewals(spaceID, withinDays)`** (all upcoming NCT/tax/service/insurance/warranty renewals, soonest first, with recurrence period), `getReQuoteBundle`, `findInsuranceForAsset`, `listExpiringDocuments`.
- **UI** — `assetusRoutes` (assets / asset/:id / asset/:id/edit / new-asset / real-estates / asset-group / optimization) and reusable components: `vehicle-card`, `asset-card`, `vehicle-engine`, `make-model-card`, `mileage-dialog`, `asset-reg-number-input`, `assets-list`, `AssetusSpaceMenuComponent`.
- **Wiring** — `provideAssetusInternal()` binds `ASSET_SERVICE` to its impl. `assetus-app` already composes it alongside `provideContactusInternal()` + `provideCalendariusInternal()`.
- **Renewals→Calendarius** already happens on the assetus side; Motorius owns no scheduling.

Conclusion: the Motorius MVP genuinely-new code is **one app + one page**.

## 3. Placement

`motorius-app` is a **new nx app in the existing assetus frontend workspace**: `assetus/frontend/apps/motorius-app` (+ `motorius-app-e2e`). Chosen for lowest integration risk — assetus libs are consumed as workspace **source**, avoiding the prebuilt-bundle peer-resolution wall a greenfield repo would hit. The Motorius **landing** stays in `sneat-co/motorius` (`landings/`, already live). The app deploys to `motorius.app/pwa` (see §7).

Trade-off accepted: the app source lives in the assetus repo, not the motorius repo (brand/repo split). Revisitable later if Motorius grows its own workspace.

## 4. Components

### 4.1 `motorius-app` shell — cloned from `assetus-app`, three changes
`apps/motorius-app/src/main.ts` mirrors `assetus-app/main.ts`:
```
bootstrapApplication(App, { providers: [
  ...getStandardSneatProviders(motoriusAppEnvironmentConfig),
  ...provideAssetusInternal(),
  ...provideContactusInternal(),      // reused Contacts pages (mechanics/dealers)
  ...provideCalendariusInternal(),    // reused Calendar (renewal reminders)
  provideAppInfo({ appId: 'motorius' as SneatApp, appTitle: 'Motorius.app' }),
  provideRouter([...appRoutes, ...authRoutes]),
  provideRolesByType(undefined),
]})
```
The three deltas vs assetus-app: (a) `appId: 'motorius'` / title; (b) Motorius theme (colours from the landing's `tokens.css`: electric-blue `#2563eb` + safety-orange `#f97316`); (c) base href `/pwa/`.

### 4.2 Routes
Mirrors `assetus-app`, substituting the space-home key `assets`→`vehicles` so the app lands on the **cockpit** rather than the raw asset list:
- `app.routes.ts`: `''` → redirect to `vehicles`; `vehicles` (app home) → a spaces-list fallback guarded by `AuthGuard` + `spaceHomeRedirectGuard('vehicles')`, which redirects a signed-in user into their active space's `vehicles` route; `space/:spaceType/:spaceID` → `motorius-space.routes`; `signed-out` → `login`; `my` → profile.
- `motorius-space.routes.ts`: `providers:[SpaceComponentBaseParams]`, a space menu (reuse `AssetusSpaceMenuComponent` for MVP), default child `redirectTo: 'vehicles'`, then the **new** `vehicles` route → `MotoriusVehiclesPageComponent` (§4.3), then `...assetusRoutes` (supplies `assets`, `asset/:id`, `asset/:id/edit`, `new-asset`, …), `...contactusRoutes`, `...calendariusRoutes`. So the cockpit is space-scoped (`space/:type/:id/vehicles`) and every drill-in reuses assetus pages.

### 4.3 The one new page — `MotoriusVehiclesPageComponent` (the cockpit)
The only genuinely-new UI. A **space-scoped** smart component (active space resolved via `SpaceComponentBaseParams`, exactly as assetus pages do) that:
- injects `ASSET_SERVICE`,
- renders `watchAssets(spaceID)` **filtered to `category === 'vehicles'`** as a grid of the reused `vehicle-card`s (the multi-vehicle household view), with an empty state + "Add vehicle" CTA routing to the reused `new-asset` page,
- renders a **"What's due" panel** from `getRenewals(spaceID, withinDays=90)` — grouped soonest-first, each row linking to its vehicle's `asset/:id`.
No new service, no new model — pure composition of existing service + card components.

## 5. Data flow

`motorius-app` → injects `ASSET_SERVICE` (bound by `provideAssetusInternal()`) → assetus impl → Firestore-via-dalgo per-space `/spaces/{spaceID}/ext/assetus/...`. Renewals already sync to Calendarius on the assetus side. Motorius persists nothing of its own.

## 6. Explicitly NOT in the MVP (YAGNI)

- **No `motorius` contract/shared/internal libs** — there is nothing to put in them yet. If a genuine gap earns reuse later (tyres, EV-charging specifics), it is added to `assetus` (where the vehicle model lives), not a Motorius fork.
- **No backend change**, no new API route (uses existing `/v0/assetus/*`).
- **No Yachtius** — same pattern applied after Motorius is proven; Yachtius surfaces the real gaps (safety-gear inventory as sub-assets, haul-out/winterisation plan, voyage log) and gets its own design.
- **No new "add vehicle" flow** — reuse assetus `new-asset` (it already has the vehicle add path + `asset-add-vehicle`).

## 7. Deployment (post-implementation, not part of the app build)

Build `motorius-app` (nx) → static `dist` served under `motorius.app/pwa` per the Sneat site-hosting-pattern, alongside the existing Astro landing at `motorius.app/` (a Cloudflare Worker routes `/pwa/*` → app, `/*` → landing, mirroring how `assetus-app` pairs with its landing worker). Firebase popup sign-in against `sneat-eur3-1`. Deferred until the app runs locally.

## 8. Testing

- **Unit (vitest):** `MotoriusHomePageComponent` — vehicles filter (only `category==='vehicles'` shown), renewals panel renders `getRenewals` results soonest-first, empty state. Mock `ASSET_SERVICE`.
- **e2e (`motorius-app-e2e`, cloned from `assetus-app-e2e`):** sign in (emulator) → land on `/vehicles` → add a vehicle via the reused flow → it appears as a `vehicle-card` → set an NCT/tax date → it shows in "What's due".
- **Build gate:** `nx build motorius-app` + `nx lint motorius-app` green; the existing assetus suites stay green (no assetus lib changes).

## 9. Risks & mitigations

| Risk | Mitigation |
|---|---|
| Consuming assetus libs mis-wires (`ASSET_SERVICE` unbound → runtime null) | Copy `assetus-app` main.ts verbatim; it already wires the token. `provideAssetusInternal()` binds every contract token in one place. |
| `appId: 'motorius'` not in `@sneat/core` `SneatApp` union | Same `as SneatApp` cast assetus-app uses; upstream-register `motorius` as a follow-up. |
| Vehicles filter should be server-side for large sets | MVP filters client-side from `watchAssets` (per-space sets are small); a `category` query param is a later assetus enhancement if needed. |
| Relabelling the space menu balloons scope | MVP reuses `AssetusSpaceMenuComponent` as-is; a Motorius menu is optional polish, not a blocker. |

## 10. Definition of done (MVP)

`nx serve motorius-app` boots against Firebase emulators; a signed-in user lands on `/vehicles`, sees their vehicles (filtered) + a "What's due" renewals panel, can add/open a vehicle via reused assetus pages; unit + e2e green; `nx build/lint motorius-app` green; assetus suites unaffected. Deployment to `motorius.app/pwa` tracked as a separate follow-up.
