# Browser CRUD e2e harness (plan)

**Goal:** a Playwright e2e that, for **every asset type** (vehicle, dwelling,
document, appliance, electronics, utility), drives the real app through
**create → list → details → delete**.

**Status (2026-07-01): GREEN.** The authenticated browser harness runs and passes
locally (6 tests) driving the REAL app UI:

- **seeded read** — all six seeded assets visible (auth injection + emulator read);
- **New asset opens the full-page wizard with a kind list (not a modal)** — the
  regression check: the assets "+" navigates to the `new-asset` page whose kind
  chooser is a tappable list;
- **create → details → delete via the wizard** for electronics, appliance and
  utility — pick kind → pick subtype → fill Name → submit → the details page
  populates on the create-redirect → re-open from the list → delete;
- **delete a seeded vehicle** — covers the delete path for a richer type whose
  create form (reg-number/VRN) isn't driven here.

Notes for anyone extending it: navigate to the wizard with `page.goto(.../new-asset)`
rather than clicking "+" mid-test — reaching it via the Ionic page transition
leaves the leaving page's router-outlet intercepting clicks. The vehicle (VRN)
and document (schema-driven) create forms are richer and left undriven; their
read/delete paths are covered via the seeded assets. This harness also caught +
fixed a real bug: the details page rendered blank on the post-create redirect
(`asset-page.component` keyed `loadAsset` off the route param alone, racing the
space context) — now gated on `spaceIDChanged$`.

Run it with:

```
cd frontend/apps/assetus-app-e2e
firebase emulators:exec --only auth,firestore --project demo-local-sneat-app \
  "pnpm exec playwright test -c playwright.crud.config.ts --project=chromium"
```

It is wired as a **manual** GitHub workflow (`.github/workflows/e2e-crud.yml`,
`workflow_dispatch`) kept OFF the default CI e2e job — the default
`playwright.config.ts` `testIgnore`s `**/*.crud.spec.ts`, so this never reddens
required CI. The **API-layer** CRUD lifecycle e2e for all six types is also
merged and green (`backend/facade4assetus/asset_lifecycle_e2e_test.go`), and the
unauthenticated app smoke (`apps/assetus-app-e2e/src/smoke.spec.ts`) runs in CI.

### Prerequisite fix: the `@sneat/contactus-services` alias

Serving the app on localhost (the harness webServer, `nx serve`) failed until we
added a pnpm **aliased dependency** in `frontend/package.json`:

```
"@sneat/contactus-services": "npm:@sneat/extension-contactus-internal@0.12.2",
```

The published `@sneat/space-components@0.9.0` still imports `ContactusServicesModule`
from the pre-rename package name `@sneat/contactus-services`, which isn't in the
workspace — so esbuild's dev-server dependency-optimization couldn't resolve it
and `nx serve` crashed. A tsconfig `paths` alias does **not** fix this (the
dep-optimizer prebundles node_modules with esbuild's own resolver, ignoring
tsconfig paths); the aliased install makes the module resolvable on disk under
the old name. This also unblocks the existing smoke e2e's webServer. Remove the
alias once `@sneat/space-components` is republished against the new name.

## Why this is non-trivial (no sibling app has it yet)

The current smoke works with **no** backend/emulator (it just checks the app
shell redirects an unauthenticated user to `/login`). A CRUD e2e needs a
**signed-in session**, **Firestore reads** (list/details go Firestore-direct via
`watchAssets`), and the **backend API** (create/delete are `POST`s to the sneat
API). On localhost the app auto-targets the Firebase emulators, but two edges
make the harness real work.

## The wiring (verified)

- On localhost the app uses `emulatorEnvironmentConfig`
  (`@sneat/app`): **project `demo-local-sneat-app`**, **Firestore
  `127.0.0.1:8080`**, **Auth `127.0.0.1:9099`**.
- Emulator config added to `firebase.json` (auth + firestore, `singleProjectMode`).
  ✅ `firebase emulators:start --project demo-local-sneat-app --only auth,firestore`
  comes up clean.
- API base URL in emulator mode = **`https://local-api.sneat.ws/v0/`** (see
  `get-standard-sneat-providers.ts`) — TLS, not clean localhost.

## The plan

1. **Global setup** (`apps/assetus-app-e2e/src/support/global-setup.ts`):
   - Start (or assume-running) the auth+firestore emulators.
   - **Seed** via the emulator REST APIs (no SDK dep):
     - Auth: `POST 127.0.0.1:9099/identitytoolkit.googleapis.com/v1/accounts:signUp`
       → a test user (`localId`, `idToken`, `refreshToken`).
     - Firestore: `PATCH 127.0.0.1:8080/v1/projects/demo-local-sneat-app/databases/(default)/documents/<path>`
       with typed JSON for: the **space** `spaces/{spaceID}` (spaceus `SpaceDbo`:
       `title`, `type`, `userIDs:[uid]`, `status:active`) and one **asset per
       type** under `spaces/{spaceID}/ext/assetus/assets/{id}` (assetus
       `AssetDbo` shape: `name/category/type/status/visibility/extraType/extra/
       spaceIDs`).
2. **Auth into the browser** — inject the firebase-js-sdk session so the app is
   signed in without the OAuth redirect: write the IndexedDB record
   `firebaseLocalStorageDb → firebaseLocalStorage → firebase:authUser:{apiKey}:{appName}`
   with `{uid,email,emailVerified,stsTokenManager:{accessToken,refreshToken,expirationTime},...}`
   from the seeded user, via a Playwright `addInitScript`. (Alternative: drive
   the auth-emulator mock OAuth screen through the redirect flow.)
3. **Create/delete** — the app `POST`s to `https://local-api.sneat.ws/v0/assetus/{create_asset,remove_asset}`.
   In the e2e, `page.route('**/local-api.sneat.ws/v0/assetus/**', …)`: apply the
   write to the Firestore emulator (so `watchAssets` reflects it) and `fulfill`
   the expected JSON. (This substitutes for running the Go backend + a TLS proxy;
   the create/delete **facades** are already covered by the API-layer e2e.)
4. **Spec** (`apps/assetus-app-e2e/src/asset-crud.crud.spec.ts`): data-driven over
   the six categories — a seeded-read test (all six seeded assets visible) plus a
   `create → list → details → delete` lifecycle per category. Create uses the
   list page's New-asset dialog; delete uses the asset edit page's "Delete
   permanently".
5. **CI** — a **separate, manual** workflow (`.github/workflows/e2e-crud.yml`,
   `workflow_dispatch`) that boots the emulators, seeds, and runs
   `playwright test -c playwright.crud.config.ts`. Kept off the default `ci.yml`
   e2e job (whose default `playwright.config.ts` `testIgnore`s `**/*.crud.spec.ts`)
   so it never reddens `main`.

## De-risking notes

- The seed's Firestore field names **must** match the app read models
  (`IAssetDbo`, spaceus `SpaceDbo`). Diff against `contract/src/dto/asset.ts` and
  `sneat-core-modules/spaceus`.
- Firestore emulator runs with open rules (no `firestore.rules` here) — fine for
  e2e; membership is enforced by the app/backend, and the seed sets `userIDs`.
- Build the spec **one type green first**, then parameterize.
