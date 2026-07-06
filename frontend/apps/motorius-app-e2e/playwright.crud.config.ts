import { defineConfig, devices } from '@playwright/test';
import { nxE2EPreset } from '@nx/playwright/preset';
import { workspaceRoot } from '@nx/devkit';

// Isolated config for the authenticated CRUD harness. Kept SEPARATE from the
// default playwright.config.ts (the unauthenticated smoke that runs in CI) so
// this never reddens the default e2e job while it is being stabilised. Run via
// `firebase emulators:exec` so the Firebase emulators are up before globalSetup
// seeds — see docs/e2e-crud-harness.md.
//
//   firebase emulators:exec --only auth,firestore --project demo-local-sneat-app \
//     "pnpm exec nx run motorius-app-e2e:e2e-crud"

const baseURL = process.env['BASE_URL'] || 'http://localhost:4200';

export default defineConfig({
  ...nxE2EPreset(__filename, { testDir: './src' }),
  testMatch: '**/*.crud.spec.ts',
  globalSetup: require.resolve('./src/support/global-setup.ts'),
  // Chromium-only: one browser is enough to validate the CRUD flows and keeps
  // the emulator-backed run fast and deterministic.
  use: {
    baseURL,
    trace: 'on-first-retry',
  },
  webServer: {
    command: 'pnpm exec nx run motorius-app:serve',
    url: 'http://localhost:4200',
    reuseExistingServer: true,
    cwd: workspaceRoot,
    // Cold CI builds the app on first request; allow a generous startup window.
    timeout: 300_000,
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
});
