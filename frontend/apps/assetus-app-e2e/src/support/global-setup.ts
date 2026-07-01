// Playwright global setup for the CRUD harness. Assumes the Firebase auth +
// firestore emulators are already running (the harness is launched via
// `firebase emulators:exec`, which guarantees that). Seeds a test user + space +
// one asset per type by running the standalone ESM seeder in a child process,
// then leaves its result in a state file the CRUD spec reads to inject the
// browser session. Spawning (rather than importing) keeps the seeder plain ESM
// and this TS project free of `.mjs` type-resolution quirks.

import { execFileSync } from 'node:child_process';
import { join } from 'node:path';

export const AUTH_STATE_FILE = join(__dirname, '.auth-state.json');
const SEED_SCRIPT = join(__dirname, 'seed.mjs');

export default function globalSetup(): void {
  execFileSync(process.execPath, [SEED_SCRIPT], {
    stdio: 'inherit',
    env: { ...process.env, SEED_STATE_OUT: AUTH_STATE_FILE },
  });
  console.log(`[global-setup] seed complete; state → ${AUTH_STATE_FILE}`);
}
