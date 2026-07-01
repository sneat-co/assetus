import { readFileSync } from 'node:fs';
import { test, expect, type Page } from '@playwright/test';
import { injectFirebaseAuth, type SeededUser } from './support/firebase-auth';
import { AUTH_STATE_FILE } from './support/global-setup';
import {
  assetPath,
  deleteDoc,
  patchField,
  writeDoc,
} from './support/firestore-rest';

// Authenticated, emulator-backed CRUD e2e driving the REAL app UI:
//  - list + details are live Firestore reads from the emulator;
//  - "New asset" is the full-page wizard (kind list → specialized form), NOT a
//    modal; create goes through that form and delete through the asset edit page.
// The backend create/remove POSTs are intercepted and applied to the Firestore
// emulator so the app's live `watchAssets` reflects them (the Go create/delete
// facades are separately covered by the API-layer e2e in
// backend/facade4assetus/asset_lifecycle_e2e_test.go).
//
// Prereqs (see docs/e2e-crud-harness.md): launched via `firebase emulators:exec`
// so the auth+firestore emulators are up before globalSetup seeds.

interface SeedState extends SeededUser {
  spaceID: string;
}

const state: SeedState = JSON.parse(readFileSync(AUTH_STATE_FILE, 'utf8'));

const assetsUrl = `/space/family/${state.spaceID}/assets`;
const newAssetUrl = `/space/family/${state.spaceID}/new-asset`;

// Seeded assets (see support/seed.mjs) — one per category, with typed extras.
const SEEDED = [
  { key: 'vehicle', id: 'a-vehicle', name: 'Test Car' },
  { key: 'dwelling', id: 'a-dwelling', name: 'Test House' },
  { key: 'document', id: 'a-document', name: 'Car policy' },
  { key: 'appliance', id: 'a-appliance', name: 'Test Boiler' },
  { key: 'electronics', id: 'a-electronics', name: 'Test Laptop' },
  { key: 'utility', id: 'a-utility', name: 'Electricity' },
];

// The kinds the full-page wizard lists (new-asset-page.component.ts categories).
const WIZARD_KINDS = [
  'Vehicle',
  'Real estate',
  'Document',
  'Appliance',
  'Electronics',
  'Utility',
];

// Categories whose add-form is a uniform "pick subtype → fill Name → submit"
// flow (canSubmit = name present) — driven end-to-end through the real wizard.
// Vehicle (reg-number/VRN) and Document (schema-driven) forms are richer; their
// read/delete paths are covered via the seeded assets below.
const WIZARD_CREATE = [
  { key: 'electronics', kind: 'Electronics', submit: 'Add device' },
  { key: 'appliance', kind: 'Appliance', submit: 'Add appliance' },
  { key: 'utility', kind: 'Utility', submit: 'Add utility' },
];

const nowIso = '2026-01-01T00:00:00Z';

// Intercept the backend create/remove POSTs (host-agnostic: works whether the
// API base is local-api.sneat.ws or a localhost override) and apply them to the
// Firestore emulator so the live list/details reads reflect them.
async function interceptBackend(page: Page): Promise<void> {
  await page.route(
    /\/v0\/assetus\/(create_asset|remove_asset)/,
    async (route) => {
      const url = route.request().url();
      const body = route.request().postDataJSON();
      if (url.includes('create_asset')) {
        // Mirror the backend's required-field validation so the e2e catches
        // forms that don't set a name (e.g. the vehicle form once did not).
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
        return;
      }
      // remove_asset: hard delete removes the doc; soft archive flips status.
      const { assetID, hardDelete } = body;
      if (hardDelete) {
        await deleteDoc(assetPath(state.spaceID, assetID));
      } else {
        await patchField(assetPath(state.spaceID, assetID), 'status', 'archived');
      }
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: '{}',
      });
    },
  );
}

const listItem = (page: Page, name: string) =>
  page.locator('ion-content ion-item', { hasText: name });

// From the assets list, open the full-page New-asset wizard via the header "+".
async function openWizard(page: Page): Promise<void> {
  await page.goto(assetsUrl);
  await page
    .locator('ion-header ion-buttons[slot="end"] ion-button')
    .first()
    .click();
  await expect(page).toHaveURL(/\/new-asset$/, { timeout: 30_000 });
}

// Open a seeded/created asset's details by tapping it in the list (the way a
// user does). Direct navigation to the details URL is avoided: the details page
// only loads the asset once the space context is ready, and the route fires
// before that on a cold navigation.
async function openDetailsFromList(page: Page, name: string): Promise<void> {
  await page.goto(assetsUrl);
  await listItem(page, name).first().click();
  await expect(page).toHaveURL(/\/asset\//, { timeout: 30_000 });
  await expect(
    page.locator('ion-content h2', { hasText: name }).first(),
  ).toBeVisible({ timeout: 30_000 });
}

// Delete the asset currently shown on its details page: Edit → Delete
// permanently → confirm; asserts we return to the list with it gone.
async function deleteFromDetails(page: Page, name: string): Promise<void> {
  await page.locator('ion-button:has-text("Edit")').first().click();
  await expect(page).toHaveURL(/\/edit$/);
  await page.locator('ion-button:has-text("Delete permanently")').click();
  const alert = page.locator('ion-alert');
  await alert.waitFor();
  await alert.getByRole('button', { name: 'Delete' }).click();
  await expect(page).toHaveURL(/\/assets$/, { timeout: 30_000 });
  await expect(listItem(page, name)).toHaveCount(0, { timeout: 30_000 });
}

test.beforeEach(async ({ page }) => {
  await injectFirebaseAuth(page, state);
  await interceptBackend(page);
});

test('signed-in user sees every seeded asset in the space list', async ({
  page,
}) => {
  await page.goto(assetsUrl);
  for (const s of SEEDED) {
    await expect(listItem(page, s.name).first()).toBeVisible({
      timeout: 30_000,
    });
  }
});

test('New asset opens the full-page wizard with a kind list (not a modal)', async ({
  page,
}) => {
  await openWizard(page);
  // Full page, not a modal.
  await expect(page.locator('ion-modal')).toHaveCount(0);
  // The kind chooser is a list of tappable items, not a dropdown.
  for (const kind of WIZARD_KINDS) {
    await expect(
      page.locator('ion-item', { hasText: kind }).first(),
    ).toBeVisible({ timeout: 30_000 });
  }
});

for (const w of WIZARD_CREATE) {
  test(`${w.key}: create via wizard → details → delete`, async ({ page }) => {
    const name = `E2E ${w.key} ${Date.now()}`;
    // Load the wizard directly (a fresh page, no stacked leaving-page whose
    // router-outlet would intercept clicks). The "+" → wizard navigation itself
    // is covered by the dedicated regression test above.
    await page.goto(newAssetUrl);

    // Pick the asset kind from the list.
    await page.locator('ion-item', { hasText: w.kind }).first().click();
    // Pick the first subtype from the specialized form's list.
    await page.locator('sneat-select-from-list ion-item').first().click();
    // Fill the name and submit.
    await page.locator('ion-input[label="Name"] input').fill(name);
    await page.locator(`ion-button:has-text("${w.submit}")`).click();

    // Create succeeded and redirected to the new asset's details page
    // (createAssetAndGoToAssetPage), which populates on that redirect.
    await expect(page).toHaveURL(/\/asset\//, { timeout: 30_000 });
    await expect(
      page.locator('ion-content h2', { hasText: name }).first(),
    ).toBeVisible({ timeout: 30_000 });

    // Re-open from the list (a clean navigation) and delete it.
    await openDetailsFromList(page, name);
    await deleteFromDetails(page, name);
  });
}

// Vehicle (Car): the rich form — pick Car, choose a country from the country
// lookup, enter a registration number, then submit. The created asset's name is
// derived from the reg number (no make/model entered), so it's unique per run.
test('vehicle (car): create via wizard → details → delete', async ({ page }) => {
  const reg = `E2E-CAR-${Date.now()}`;
  await page.goto(newAssetUrl);
  await page.locator('ion-item', { hasText: 'Vehicle' }).first().click();
  await page
    .locator('sneat-select-from-list ion-item', { hasText: 'Car' })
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

  await expect(page).toHaveURL(/\/asset\//, { timeout: 30_000 });
  await expect(
    page.locator('ion-content h2', { hasText: reg }).first(),
  ).toBeVisible({ timeout: 30_000 });

  await openDetailsFromList(page, reg);
  await deleteFromDetails(page, reg);
});

// Dwelling (House): pick House then submit. Its name is a fixed default ("My
// dwelling"), so clear any leftover first to keep the delete assertion sound.
test('dwelling (house): create via wizard → details → delete', async ({
  page,
}) => {
  const name = 'My dwelling';
  await page.goto(newAssetUrl);
  await page.locator('ion-item', { hasText: 'Real estate' }).first().click();
  await page
    .locator('sneat-select-from-list ion-item', { hasText: 'House' })
    .first()
    .click();
  await page.locator('ion-button:has-text("Add dwelling")').click();

  await expect(page).toHaveURL(/\/asset\//, { timeout: 30_000 });
  await openDetailsFromList(page, name);
  await deleteFromDetails(page, name);
});

// Document: the schema-driven form — pick "Life insurance" (the only UI-listed
// doc type that requires just a number, no date-picker), give it a title and a
// policy number, then submit. The document form collects a `title`; the backend
// requires a non-empty `name` for every category, so the form mirrors title →
// name (regression: it previously sent only title and a real create 400'd).
test('document (life insurance): create via wizard → details → delete', async ({
  page,
}) => {
  const name = `E2E doc ${Date.now()}`;
  await page.goto(newAssetUrl);
  await page.locator('ion-item', { hasText: 'Document' }).first().click();
  await page
    .locator('sneat-select-from-list ion-item', { hasText: 'Life insurance' })
    .first()
    .click();
  await page.locator('ion-input[label="Title"] input').fill(name);
  // `number` is required for life insurance. Its label is a property binding
  // (not reflected to the attribute), so target the static placeholder instead.
  await page
    .locator('ion-input[placeholder="Document / policy number"] input')
    .fill('POL-12345');
  await page.locator('ion-button:has-text("Add document")').click();

  await expect(page).toHaveURL(/\/asset\//, { timeout: 30_000 });
  await expect(
    page.locator('ion-content h2', { hasText: name }).first(),
  ).toBeVisible({ timeout: 30_000 });

  await openDetailsFromList(page, name);
  await deleteFromDetails(page, name);
});
