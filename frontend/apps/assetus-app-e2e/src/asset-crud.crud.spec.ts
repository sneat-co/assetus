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

// Authenticated, emulator-backed CRUD e2e for every asset category. Drives the
// real app UI: list + details are live Firestore reads from the emulator;
// create + delete go through the real forms, whose backend POSTs
// (create_asset / remove_asset) are intercepted and applied to the Firestore
// emulator so the app's live `watchAssets` reflects them (the Go backend is not
// run in the browser harness — its create/delete facades are covered by the
// API-layer e2e in backend/facade4assetus/asset_lifecycle_e2e_test.go).
//
// Prereqs (see docs/e2e-crud-harness.md): launched via `firebase emulators:exec`
// so the auth+firestore emulators are up before globalSetup seeds.

interface SeedState extends SeededUser {
  spaceID: string;
}

const state: SeedState = JSON.parse(readFileSync(AUTH_STATE_FILE, 'utf8'));

const assetsUrl = `/space/family/${state.spaceID}/assets`;

// Seeded assets (see support/seed.mjs) — one per category, with typed extras.
const SEEDED = [
  { key: 'vehicle', name: 'Test Car' },
  { key: 'dwelling', name: 'Test House' },
  { key: 'document', name: 'Car policy' },
  { key: 'appliance', name: 'Test Boiler' },
  { key: 'electronics', name: 'Test Laptop' },
  { key: 'utility', name: 'Electricity' },
];

// Categories the create dialog offers; label = titleize(value) (see contract).
const CATEGORIES = [
  { key: 'vehicle', category: 'vehicles', label: 'Vehicles' },
  { key: 'dwelling', category: 'dwelling', label: 'Dwelling' },
  { key: 'document', category: 'document', label: 'Document' },
  { key: 'appliance', category: 'appliances', label: 'Appliances' },
  { key: 'electronics', category: 'electronics', label: 'Electronics' },
  { key: 'utility', category: 'utility', label: 'Utility' },
];

const nowIso = '2026-01-01T00:00:00Z';

// Intercept the backend create/remove POSTs and apply them to the Firestore
// emulator, so the live list/details reads reflect them.
async function interceptBackend(page: Page): Promise<void> {
  await page.route(
    /local-api\.sneat\.ws\/v0\/assetus\/(create_asset|remove_asset)/,
    async (route) => {
      const url = route.request().url();
      const body = route.request().postDataJSON();
      if (url.includes('create_asset')) {
        const id = `e2e-created-${body.category}-${Date.now()}`;
        await writeDoc(assetPath(state.spaceID, id), {
          name: body.name,
          category: body.category,
          condition: body.condition,
          visibility: body.visibility,
          status: 'active',
          description: body.description,
          location: body.location,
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

async function selectIonOption(
  page: Page,
  select: ReturnType<Page['locator']>,
  optionLabel: string,
): Promise<void> {
  await select.click();
  const alert = page.locator('ion-alert');
  await alert.waitFor();
  await alert.getByRole('radio', { name: optionLabel, exact: true }).click();
  await alert.getByRole('button', { name: 'OK' }).click();
  await alert.waitFor({ state: 'hidden' });
}

const listItem = (page: Page, name: string) =>
  page.locator('ion-content ion-item', { hasText: name });

test.beforeEach(async ({ page }) => {
  await injectFirebaseAuth(page, state);
  await interceptBackend(page);
});

test('signed-in user sees every seeded asset in the space list', async ({
  page,
}) => {
  await page.goto(assetsUrl);
  // Auth injection + emulator read: all six seeded assets render.
  for (const s of SEEDED) {
    await expect(listItem(page, s.name).first()).toBeVisible({
      timeout: 30_000,
    });
  }
});

for (const c of CATEGORIES) {
  test(`${c.key}: create → list → details → delete`, async ({ page }) => {
    const name = `E2E ${c.key} ${Date.now()}`;
    await page.goto(assetsUrl);

    // CREATE — open the New asset dialog, fill it, submit.
    await page
      .locator('ion-header ion-buttons[slot="end"] ion-button')
      .first()
      .click();
    const modal = page.locator('ion-modal');
    await modal.waitFor();
    await modal.locator('ion-input[label="Name"] input').fill(name);
    await selectIonOption(page, modal.locator('ion-select[label="Category"]'), c.label);
    await modal.locator('ion-button:has-text("Create asset")').click();
    await modal.waitFor({ state: 'hidden' });

    // LIST — the new asset appears (live Firestore watch after the write).
    await expect(listItem(page, name).first()).toBeVisible({ timeout: 30_000 });

    // DETAILS — open it; the read-only page shows its name.
    await listItem(page, name).first().click();
    await expect(page.locator('assetus-asset-page')).toBeAttached();
    await expect(
      page.locator('ion-content h2', { hasText: name }).first(),
    ).toBeVisible({ timeout: 30_000 });
    await expect(page).toHaveURL(/\/asset\//);

    // DELETE — Edit → Delete permanently → confirm; asset leaves the list.
    await page.locator('ion-button:has-text("Edit")').first().click();
    await expect(page).toHaveURL(/\/edit$/);
    await page.locator('ion-button:has-text("Delete permanently")').click();
    const alert = page.locator('ion-alert');
    await alert.waitFor();
    await alert.getByRole('button', { name: 'Delete' }).click();

    // Back on the list, the deleted asset is gone.
    await expect(page).toHaveURL(/\/assets$/, { timeout: 30_000 });
    await expect(listItem(page, name)).toHaveCount(0, { timeout: 30_000 });
  });
}
