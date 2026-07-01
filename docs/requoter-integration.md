# ReQuoter integration — Assetus read contract

**Status:** Ready (2026-06-30). This documents how **ReQuoter** (and the FillLess
consented-view layer) reads the artefacts Assetus owns to assemble a **car
re-quote**. Assetus is the *source of truth*; ReQuoter reads, it never writes
Assetus's records.

> **Requires `github.com/sneat-co/assetus/backend` `v0.3.0`+.** `v0.2.0` added the
> `insurance` document type + the read endpoints; **`v0.3.0`** adds the generalized
> **`coversAssetID`** link (with `insuredAssetID` kept as a legacy alias),
> **home/life insurance + warranty** document types, appliance/electronics/utility
> typed extras, and the unified **`renewals`** feed. Depend on the published
> version (`go get github.com/sneat-co/assetus/backend@v0.3.0`), not a local
> `replace`. Cut releases with the **Release backend module** workflow
> (`.github/workflows/release-backend.yml`, or `gh workflow run
> release-backend.yml -f bump=minor`).

## The car-re-quote artefacts

A car re-quote needs three Assetus artefacts, all stored as **assets** under
`/spaces/{spaceID}/ext/assetus/assets/{assetID}` (Firestore via dalgo):

| Artefact | How to select it | Key fields (typed `extra`) |
|---|---|---|
| **Vehicle** | `dbo.category == 'vehicles'` | `extra` (`IAssetVehicleExtra`): `make`, `model`, `regNumber`, `vin`, engine data, `nctExpires`/`taxExpires`/`nextServiceDue`; plus asset `yearOfBuild`, `estimatedValue` |
| **Insurance policy** | `dbo.category == 'document' && dbo.type == 'insurance'` | `extra` (`IAssetDocumentExtra`): `number` (policy no.), `issuedBy` (insurer), `expiresOn` (renewal), **`insuredAssetID`** (→ the vehicle's asset id) |
| **Driving licence** | `dbo.category == 'document' && dbo.type == 'driving_license'` | `extra` (`IAssetDocumentExtra`): `number`, `countryID`, `expiresOn` |

**The join:** a document points at the asset it covers via
**`extra.coversAssetID`** (`v0.3.0`; `extra.insuredAssetID` is the legacy
insurance-specific alias, kept in sync for insurance). So "the current policy for
this car" = the `insurance`/`home_insurance` document whose `coversAssetID` (or
`insuredAssetID`) equals the vehicle's id (pick the latest `expiresOn` if
several). A `warranty` document covers a vehicle/appliance/electronics the same
way. The `insurance_for_asset` + `requote_bundle` endpoints match on either
field.

`expiresOn` is the **renewal trigger**: when a policy's `expiresOn` approaches,
that is the moment to prompt a re-quote.

## How to read

Two equivalent paths — use whichever fits the consumer:

1. **Server-side REST** (membership-gated, for a backend consumer; auth
   required, non-members get `401`/unauthorized):
   - **★ One-call re-quote bundle (recommended):**
     **`GET /v0/assetus/requote_bundle?spaceID=&vehicleID={vehicleID}`** →
     `{ "vehicle": { "id", "asset" }, "policies": [...], "licences": [...] }` —
     the vehicle, the insurance policies covering it (latest expiry first), and
     the Space's driving licences, in one request. Everything needed to prefill a
     car re-quote.
   - `GET /v0/assetus/assets?spaceID={spaceID}` →
     `{ "assets": [ { "id": "...", "asset": <AssetDbo> }, ... ] }`. Filter by the
     table above. Single asset: `GET /v0/assetus/asset?spaceID=&assetID=`.
   - **`GET /v0/assetus/insurance_for_asset?spaceID=&assetID={vehicleID}`** →
     `{ "policies": [ { "id", "asset" }, ... ] }` — the insurance documents whose
     `extra.insuredAssetID == vehicleID`, **latest expiry first** (element 0 is
     the current policy). The direct ReQuoter car → current-policy lookup.
   - **`GET /v0/assetus/expiring_documents?spaceID=&withinDays=N`** (default
     `N=90`) → `{ "documents": [ { "id", "docType", "expiresOn", "asset" }, ... ] }`
     — document assets whose `expiresOn` is on or before today+N (incl. already
     expired), **soonest first**.
   - **★ `GET /v0/assetus/renewals?spaceID=&withinDays=N`** (default `N=365`) →
     `{ "renewals": [ { "assetID", "assetName", "category", "kind", "dueOn",
     "period" }, ... ] }` — the **unified** upcoming renewals across *all* asset
     types (documents, utilities, warranties, vehicle NCT/tax/service, appliance
     service), soonest first. `period` is `"yearly"` (insurance/utility/NCT/tax/
     service — a Calendarius **recurring yearly** happening) or `"once"`
     (passport/warranty). This is the renewal-happening source.

2. **Firestore-direct** (for an in-app/Angular consumer, the same path the
   Assetus web app uses): read the collection
   `/spaces/{spaceID}/ext/assetus/assets` and filter client-side, or query on the
   **indexed fields** below.

### Indexed fields (for efficient Firestore queries)
- Document `extra`: **`expiresOn`**, `effectiveFrom`, **`insuredAssetID`** — so
  "policies covering asset X" and "documents expiring before date D" are
  queryable.
- Vehicle `extra`: `make`, `model`, `make+model`, `regNumber`, `vin`.

## Types (don't fork — import the contract)

The wire shapes are published as the TypeScript contract package
**`@sneat/extension-assetus-contract`** (mirrors the Go backend exactly). Import
these rather than re-declaring them:

- `IAssetDbo` / `IAssetBrief` — the asset record.
- `IAssetVehicleExtra`, `IAssetDocumentExtra` (incl. `insuredAssetID`),
  `IAssetDwellingExtra` — typed `extra` payloads.
- `AssetCategory` (incl. `'document'`, `'vehicles'`), `AssetDocumentType` (incl.
  `'driving_license'`, `'insurance'`), `docTypeSchema()` /
  `standardDocTypesByID` — per-doc-type field rules.
- **Response shapes** for the read endpoints above: `IReQuoteBundle`,
  `IAssetListItem`, `IListAssetsResponse`, `IInsuranceForAssetResponse`,
  `IExpiringDocument`, `IExpiringDocumentsResponse`, `IRenewalItem`,
  `IRenewalsResponse`.
- **New asset-type extras** (`v0.3.0`): `IAssetApplianceExtra`,
  `IAssetElectronicsExtra`, `IAssetUtilityExtra`; `IAssetVehicleExtra.warrantyExpiresOn`.

Backend equivalents live in `backend/dbo4assetus`, `backend/extras4assetus`,
`backend/const4assetus`.

## Boundaries (what Assetus does and does not do)

- Assetus owns ownership truth + the artefacts above. It exposes them read-only
  to ReQuoter (directly or via FillLess's consented view).
- Assetus does **not** broker quotes, store cover preferences, or talk to
  providers — that is ReQuoter's job. ReQuoter stores its insurance-specific
  fields itself; it reads the *facts* (vehicle, policy, licence) from Assetus.
- ReQuoter must not write Assetus records. Lifecycle changes (e.g. a new policy)
  are made through Assetus's own create/update APIs by the user.

## Related

- Spec: [`backstage` → `spec/ideas/assetus-integrations.md`](https://github.com/sneat-co/backstage/blob/main/spec/ideas/assetus-integrations.md), [`assetus-documents.md`](https://github.com/sneat-co/backstage/blob/main/spec/ideas/assetus-documents.md)
- Roadmap: [`backstage` → `docs/roadmaps/assetus.md`](https://github.com/sneat-co/backstage/blob/main/docs/roadmaps/assetus.md)
- A future `ext.<module>` brief / FillLess consented-view mapping can layer on top of this read contract without reshaping Assetus.
