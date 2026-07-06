import { readFileSync } from 'node:fs';
import { test, expect, type Page } from '@playwright/test';
import { injectFirebaseAuth, type SeededUser } from './support/firebase-auth';
import { AUTH_STATE_FILE } from './support/global-setup';
import { assetPath, writeDoc } from './support/firestore-rest';

// Authenticated, emulator-backed boats-cockpit smoke driving the REAL app UI.
// One happy path only (per plan):
//   sign in (seeded Firebase session) → seeded space → the Yachtius boats
//   cockpit (`/space/:type/:id/boats`, a live Firestore read via
//   assetService.watchAssets filtered to category==='vehicles' && type==='boat')
//   → add a boat through the REUSED assetus new-asset wizard (full-page, not a
//   modal) → it appears under the cockpit's "My boats" list.
//
// Every helper/selector below is copied UNCHANGED from the assetus CRUD e2e
// (apps/assetus-app-e2e/src/asset-crud.crud.spec.ts) — the seed, the sign-in
// injection, the "+" header button, and the Vehicle→Boat→country→reg# wizard
// steps are the same reused assetus flow (the assetus asset-add-vehicle
// component offers Boat with the same country + registration-number steps as
// Car); only the URL (boats cockpit instead of the assets list), the Boat
// subtype, and the trimmed-to-create interceptBackend are specific to this spec.
//
// Prereqs (see docs/e2e-crud-harness.md): launched via `firebase emulators:exec`
// so the auth+firestore emulators are up before globalSetup seeds.

interface SeedState extends SeededUser {
  spaceID: string;
}

const state: SeedState = JSON.parse(readFileSync(AUTH_STATE_FILE, 'utf8'));

const boatsUrl = `/space/family/${state.spaceID}/boats`;

const nowIso = '2026-01-01T00:00:00Z';

// Intercept the backend create_asset POST (host-agnostic: works whether the
// API base is local-api.sneat.ws or a localhost override) and apply it to the
// Firestore emulator so the cockpit's live watchAssets reflects the new boat.
// Trimmed from assetus-app-e2e's interceptBackend to the create path this
// one-spec smoke needs (no remove_asset — this spec doesn't delete).
async function interceptBackend(page: Page): Promise<void> {
  await page.route(/\/v0\/assetus\/create_asset/, async (route) => {
    const body = route.request().postDataJSON();
    // Mirror the backend's required-field validation, same as the assetus
    // CRUD e2e, so this smoke catches forms that don't set a name.
    if (!body.name || !String(body.name).trim()) {
      await route.fulfill({
        status: 400,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'missing required field: name' }),
      });
      return;
    }
    const id = `e2e-created-${body.category}-${Date.now()}`;
    await writeDoc(assetPath(state.spaceID, id), {
      name: body.name,
      category: body.category,
      type: body.type,
      condition: body.condition ?? 'good',
      visibility: body.visibility,
      status: 'active',
      extraType: body.extraType,
      extra: body.extra,
      spaceIDs: [state.spaceID],
      createdAt: nowIso,
      createdBy: state.uid,
      updatedAt: nowIso,
      updatedBy: state.uid,
    });
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ id }),
    });
  });
}

// Same helper as assetus-app-e2e's listItem: a generic ion-item text match
// within ion-content. The registration number is unique per run (timestamped)
// so this unambiguously targets the "My boats" row without needing a more
// specific (invented) selector.
const listItem = (page: Page, name: string) =>
  page.locator('ion-content ion-item', { hasText: name });

test.beforeEach(async ({ page }) => {
  await injectFirebaseAuth(page, state);
  await interceptBackend(page);
});

// Boat: the same rich-form flow as assetus-app-e2e's "vehicle (car)" case —
// pick Boat, choose a country from the country lookup, enter a registration
// number, submit — but starting from the Yachtius boats cockpit and asserting
// the created boat lands back under "My boats" instead of just the details page.
test('signed-in user adds a boat and sees it under My boats', async ({
  page,
}) => {
  const reg = `E2E-BOAT-${Date.now()}`;

  // From the boats cockpit, open the full-page wizard via the header "+"
  // (same interaction/selector as assetus-app-e2e's openWizard()).
  await page.goto(boatsUrl);
  await page
    .locator('ion-header ion-buttons[slot="end"] ion-button')
    .first()
    .click();
  await expect(page).toHaveURL(/\/new-asset$/, { timeout: 30_000 });

  await page.locator('ion-item', { hasText: 'Vehicle' }).first().click();
  await page
    .locator('sneat-select-from-list ion-item', { hasText: 'Boat' })
    .first()
    .click();
  // Country lookup (sneat-country-input list mode) — reveals the reg-number field.
  await page
    .locator('sneat-country-input ion-item', { hasText: 'Ireland' })
    .first()
    .click();
  // Registration number → enables the "Add vehicle" submit.
  await page.locator('ion-input[label="Registration #"] input').fill(reg);
  await page.locator('ion-button:has-text("Validate")').click();
  await page.locator('ion-button:has-text("Add vehicle")').click();

  // Create succeeded and redirected to the new asset's details page
  // (createAssetAndGoToAssetPage), which populates on that redirect.
  await expect(page).toHaveURL(/\/asset\//, { timeout: 30_000 });
  await expect(
    page.locator('ion-content h2', { hasText: reg }).first(),
  ).toBeVisible({ timeout: 30_000 });

  // Back on the boats cockpit (a clean navigation — the cockpit only populates
  // once the space context is ready, same rationale as assetus-app-e2e's
  // openDetailsFromList), the new boat shows up under "My boats".
  await page.goto(boatsUrl);
  await expect(listItem(page, reg).first()).toBeVisible({ timeout: 30_000 });
});
