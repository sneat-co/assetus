# assetus

Assetus — the Sneat **ownership system of record**. A Sneat **Space** owns
physical **Assets** carrying typed metadata, condition, an ownership-lifecycle
status, visibility, and an append-only per-asset history. The owning Space can
transfer an asset to another Space. Assetus answers *"what do we own?"*; a later
**Yardius** sharing layer reads a pinned contract and owns all sharing
transactions — Assetus never embeds borrow/lend/sell logic.

**License:** [AGPL-3.0](LICENSE)

> ✅ **Ready for ReQuoter integration.** Assetus now captures the car-re-quote
> artefacts — the **vehicle**, the **driving licence**, and the **insurance
> policy** (a first-class document type) linked to the car it covers via
> `extra.insuredAssetID` — and exposes them read-only via
> `GET /v0/assetus/assets?spaceID=` (membership-gated) or Firestore-direct, with
> `expiresOn`/`insuredAssetID` indexed for renewal/lookup. The read contract for
> ReQuoter/Formius is documented in
> **[`docs/requoter-integration.md`](docs/requoter-integration.md)**.

## Repository layout

This repo hosts independent toolchains in subdirectories — neither
`package.json` nor `go.mod` lives at the repo root (mirrors the
[`listus`](https://github.com/sneat-co/listus) layout):

| Directory | Stack | Description |
|-----------|-------|-------------|
| [`backend/`](backend) | Go 1.26 | The `assetus` space module (Firestore via dalgo under `/spaces/{spaceID}/ext/assetus/...`) |
| [`frontend/`](frontend) | Nx · Angular · Ionic · pnpm | The `assetus-app` standalone app and the `@sneat/extension-assetus-*` libraries (see [Frontend](#frontend)) |
| [`landings/`](landings) | Astro · pnpm | The [assetus.app](https://assetus.app) marketing landing site, deployed to Cloudflare Workers (static assets) via `wrangler` (see [Landings](#landings)) |

## Backend

The backend is a Sneat **space module** persisted on **Firestore via dalgo**
under `/spaces/{spaceID}/ext/assetus/...`, the same convention as `contactus`,
`eventus`, and `listus`. Membership of the owning Space (`spaceus`) is the access
boundary.

```bash
cd backend
go build ./...
go test ./...
```

### Data model

- **`Asset`** aggregate at `/spaces/{spaceID}/ext/assetus/assets/{assetID}` —
  `name`, `description?`, `category`, `condition`, `status`, `visibility`, and
  optional `acquisitionDate` / `purchasePrice` / `estimatedValue` / `location` /
  `notes` / `tags[]`. `photos[]` and `ext.yardius` are **reserved but not
  populated** in the MVP.
- **`AssetHistoryEvent`** append-only child collection at
  `…/assets/{assetID}/history/{eventID}`.
- **Closed enums** validated on write: `Category`, `Condition`, `Status`
  (`Active`/`Transferred`/`Archived`/`Disposed`/`Lost` only — sharing/availability
  states such as `Borrowed`/`Reserved` are rejected), `Visibility`.
- **Owner == owning Space**; the owner **type** is derived from the Space type
  (`private`→Individual, `family`→Family, `club`→SportsClub, `company`→Organisation;
  `community`→Community and `school`→School once those `spaceus` space types ship).

Spec: [`sneat-co/backstage` → `spec/features/assetus-mvp`](https://github.com/sneat-co/backstage/tree/main/spec/features/assetus-mvp).

## Frontend

```bash
cd frontend
pnpm install
npx nx build assetus-app
npx nx run-many -t lint test
```

### Library structure (extension library-architecture convention)

The assetus frontend follows the **extension library-architecture** convention —
an extension is split into three libraries by *runtime weight* and *visibility*,
so other repos can depend on a light **contract** instead of the full bundle, and
cross-extension calls go through dependency-inverted `InjectionToken`s rather than
direct implementation imports. The convention is defined in
[`sneat-co/sneat-libs` → `spec/features/extension-library-architecture`](https://github.com/sneat-co/sneat-libs/tree/main/spec/features/extension-library-architecture/README.md).

| Lib | nx tags | Holds | May depend on |
|-----|---------|-------|---------------|
| [`@sneat/extension-assetus-contract`](frontend/libs/extensions/assetus/contract) | `type:contract` | Asset DTOs/types/enums + the `ASSET_SERVICE` `InjectionToken` (`IAssetService`). Runtime-light — no components/services. | other contracts + foundational `@sneat/*` |
| [`@sneat/extension-assetus-shared`](frontend/libs/extensions/assetus/shared) | `type:shared` | The app-facing UI: routing, pages, components, space-menu. Obtains services via the `ASSET_SERVICE` token. | `-contract` + foundational — **never `-internal`** |
| [`@sneat/extension-assetus-internal`](frontend/libs/extensions/assetus/internal) | `type:internal` | `AssetService` + `provideAssetusInternal()`. Private implementation. | `-contract` / `-shared` + foundational |

The boundary matrix is enforced by `@nx/enforce-module-boundaries` in
`frontend/eslint.config.mjs` (a `type:shared → type:internal` import fails lint).
`-internal` is consumed only by the composition-root **app**, which wires
`provideAssetusInternal()` at bootstrap (`frontend/apps/assetus-app/src/main.ts`)
to bind `ASSET_SERVICE` to the concrete `AssetService`.

The local plan that performed this split:
[`spec/plans/extension-library-architecture.md`](spec/plans/extension-library-architecture.md).

## Landings

The [assetus.app](https://assetus.app) marketing site is a static [Astro](https://astro.build)
project deployed to **Cloudflare Workers** (static assets) as the worker `assetus`.

```bash
cd landings
pnpm install
pnpm build                              # → ./dist
npx wrangler deploy --config wrangler.jsonc
```

`landings/wrangler.jsonc` declares `assetus.app` and `www.assetus.app` as
Cloudflare **Custom Domains**. Attaching a custom domain requires a token with
`Zone:DNS:Edit` — a plain OAuth / `workers`-only token can deploy the worker
(it serves on `*.workers.dev`) but **cannot** attach the domains. Do that once
in the Cloudflare dashboard (Workers → `assetus` → Settings → Domains & Routes →
add `assetus.app` + `www.assetus.app`), or deploy with a `CLOUDFLARE_API_TOKEN`
that includes `Zone:DNS:Edit`; afterwards CI (`.github/workflows/deploy-landings.yml`,
manual `workflow_dispatch`) keeps them in sync.

## Standards

This is a **Sneat extension** — build it against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)** — backend wiring, frontend apps, and UX conventions.
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)** — cards, buttons, lists, page layout, forms, modals, and loading/empty/error states.
- **[Screen flows & the UI component checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)** — read **before** building any form, page, or wizard: it covers how screens connect (entry → action → exit) so they don't end up orphaned.

## Funnel channels

Runtime user-flow hand-offs this product takes part in — how it feeds, and is
fed by, the rest of the Sneat ecosystem. Canonical map (all products, chains
and statuses): [backstage `docs/architecture/funnel-map.md`](https://github.com/sneat-co/backstage/blob/main/docs/architecture/funnel-map.md); [the record format](https://github.com/sneat-co/backstage/blob/main/docs/standards/funnel-channels-format.md).

These are **not** spec dependencies — see this product's backstage Idea doc
(`Related Ideas`) for those. Rows are verbatim excerpts of the canonical map;
edit them there, not here.

### Outbound

| ID | Source | Target | Channel | Trigger | Payload | Acquisition role | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FC-assetus-budgetus-01 | assetus | budgetus | renewal-to-budget-line | User records an asset renewal with a cost | Recurring budget line | retains:sneat-app — owner | building | Same projection code; `getRenewals` in assetus, bound by the data source in open `sneat-apps` PR #3503 — **see note B1** |
| FC-assetus-remindius-01 | assetus | remindius | maintenance-due-to-responsibility | User records an asset service or expiry date | Reminder/responsibility (`sourceProduct=assetus`) | acquires:remindius — owner | planned | [`remindius` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/remindius.md): "as a car owner (Assetus), I'm reminded my car service is due"; `assetus` in the `sourceProduct` enum |

### Inbound

| ID | Source | Target | Channel | Trigger | Payload | Acquisition role | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FC-renewon-assetus-01 | renewon | assetus | consented-save-things | User approves a discovered renewed thing | Asset record | acquires:sneat-app — renewer | planned | [`renewon` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md); repo is a scaffold |
