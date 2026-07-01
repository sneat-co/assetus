// Seed the Firebase emulators for the assetus browser CRUD e2e: a test user (auth
// emulator) + a space + one asset per type (firestore emulator). Uses the
// emulator REST APIs only — no firebase-admin dependency.
//
// Env (defaults match the app's emulatorEnvironmentConfig):
//   PROJECT_ID         demo-local-sneat-app
//   FIRESTORE_EMULATOR 127.0.0.1:8080
//   AUTH_EMULATOR      127.0.0.1:9099
//
// Usage: node src/support/seed.mjs   (with emulators running)

const PROJECT = process.env.PROJECT_ID || 'demo-local-sneat-app';
const FS = process.env.FIRESTORE_EMULATOR || '127.0.0.1:8080';
const AUTH = process.env.AUTH_EMULATOR || '127.0.0.1:9099';

export const TEST_EMAIL = 'e2e@assetus.test';
export const SPACE_ID = 'e2e-family';

// --- Firestore typed-value conversion (REST wants {stringValue}/{mapValue}/…) ---
function toValue(v) {
  if (v === null || v === undefined) return { nullValue: null };
  if (typeof v === 'string') return { stringValue: v };
  if (typeof v === 'boolean') return { booleanValue: v };
  if (typeof v === 'number')
    return Number.isInteger(v)
      ? { integerValue: String(v) }
      : { doubleValue: v };
  if (Array.isArray(v))
    return { arrayValue: { values: v.map(toValue) } };
  if (typeof v === 'object')
    return { mapValue: { fields: toFields(v) } };
  return { stringValue: String(v) };
}
function toFields(obj) {
  const fields = {};
  for (const [k, val] of Object.entries(obj)) {
    if (val === undefined) continue;
    fields[k] = toValue(val);
  }
  return fields;
}

async function writeDoc(path, obj) {
  const url = `http://${FS}/v1/projects/${PROJECT}/databases/(default)/documents/${path}`;
  const res = await fetch(url, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ fields: toFields(obj) }),
  });
  if (!res.ok) {
    throw new Error(`writeDoc ${path} → ${res.status}: ${await res.text()}`);
  }
  return res.json();
}

const PASSWORD = 'e2e-password';

async function authCall(endpoint, email) {
  const url = `http://${AUTH}/identitytoolkit.googleapis.com/v1/accounts:${endpoint}?key=fake-api-key`;
  const res = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password: PASSWORD, returnSecureToken: true }),
  });
  return res;
}

// Idempotent: create the test user, or (if it already exists in a re-used
// emulator) sign in to get fresh tokens.
async function signUpUser(email) {
  let res = await authCall('signUp', email);
  if (!res.ok) {
    const text = await res.text();
    if (text.includes('EMAIL_EXISTS')) {
      res = await authCall('signInWithPassword', email);
      if (!res.ok) {
        throw new Error(`signIn → ${res.status}: ${await res.text()}`);
      }
    } else {
      throw new Error(`signUp → ${res.status}: ${text}`);
    }
  }
  return res.json(); // { localId, idToken, refreshToken, email, ... }
}

const now = '2026-01-01T00:00:00Z';

// One asset per type, with the fields the app read-model + renewals expect.
// (uid isn't needed to build the asset bodies; seed() stamps created/updatedBy.)
export const seedAssets = () => [
  {
    id: 'a-vehicle', name: 'Test Car', category: 'vehicles', type: 'car',
    status: 'active', visibility: 'family', extraType: 'vehicle',
    extra: { make: 'Toyota', model: 'Corolla', nctExpires: '2027-01-01' },
  },
  {
    id: 'a-dwelling', name: 'Test House', category: 'dwelling', type: 'house',
    status: 'active', visibility: 'family', extraType: 'dwelling',
    extra: { numberOfBedrooms: 3 },
  },
  {
    id: 'a-document', name: 'Car policy', category: 'document', type: 'insurance',
    status: 'active', visibility: 'family', extraType: 'document',
    extra: { docType: 'insurance', number: 'POL-1', expiresOn: '2027-01-01', coversAssetID: 'a-vehicle' },
  },
  {
    id: 'a-appliance', name: 'Test Boiler', category: 'appliances', type: 'boiler',
    status: 'active', visibility: 'family', extraType: 'appliance',
    extra: { make: 'Worcester', nextServiceDue: '2027-01-01' },
  },
  {
    id: 'a-electronics', name: 'Test Laptop', category: 'electronics', type: 'laptop',
    status: 'active', visibility: 'family', extraType: 'electronics',
    extra: { make: 'Apple', serialNumber: 'C02X' },
  },
  {
    id: 'a-utility', name: 'Electricity', category: 'utility', type: 'electricity',
    status: 'active', visibility: 'family', extraType: 'utility',
    extra: { provider: 'Electric Ireland', renewalDate: '2027-01-01' },
  },
];

export async function seed() {
  const user = await signUpUser(TEST_EMAIL);
  const uid = user.localId;

  // Space (spaceus SpaceDbo): title + type required, userIDs = membership.
  await writeDoc(`spaces/${SPACE_ID}`, {
    title: 'E2E Family',
    type: 'family',
    status: 'active',
    userIDs: [uid],
    createdAt: now,
    createdBy: uid,
    updatedAt: now,
    updatedBy: uid,
  });

  for (const a of seedAssets()) {
    const { id, ...dbo } = a;
    await writeDoc(`spaces/${SPACE_ID}/ext/assetus/assets/${id}`, {
      ...dbo,
      spaceIDs: [SPACE_ID],
      createdAt: now,
      createdBy: uid,
      updatedAt: now,
      updatedBy: uid,
    });
  }
  return { uid, idToken: user.idToken, refreshToken: user.refreshToken, spaceID: SPACE_ID };
}

// Run directly: `node src/support/seed.mjs`
// When SEED_STATE_OUT is set, write the full seeded state (incl. tokens) there
// so a Playwright global-setup can spawn this and read the result (avoids
// importing this ESM module from the TS test project).
if (import.meta.url === `file://${process.argv[1]}`) {
  seed()
    .then(async (r) => {
      const out = process.env.SEED_STATE_OUT;
      if (out) {
        const { writeFile } = await import('node:fs/promises');
        await writeFile(
          out,
          JSON.stringify(
            {
              uid: r.uid,
              email: TEST_EMAIL,
              idToken: r.idToken,
              refreshToken: r.refreshToken,
              spaceID: r.spaceID,
            },
            null,
            2,
          ),
        );
      }
      console.log('✅ seeded', JSON.stringify({ uid: r.uid, spaceID: r.spaceID }));
    })
    .catch((e) => {
      console.error('❌ seed failed:', e.message);
      process.exit(1);
    });
}
