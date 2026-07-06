// Minimal typed Firestore-emulator REST client for the CRUD harness. The app's
// create/delete go through the sneat backend (POST https://local-api.sneat.ws),
// which isn't run in the browser harness; the spec intercepts those POSTs and
// applies the effect straight to the Firestore emulator here so the app's live
// `watchAssets` reflects it. Mirrors the typed-value conversion in seed.mjs.

const PROJECT = process.env['PROJECT_ID'] || 'demo-local-sneat-app';
const FS = process.env['FIRESTORE_EMULATOR'] || '127.0.0.1:8080';

type FsValue =
  | { nullValue: null }
  | { stringValue: string }
  | { booleanValue: boolean }
  | { integerValue: string }
  | { doubleValue: number }
  | { arrayValue: { values: FsValue[] } }
  | { mapValue: { fields: Record<string, FsValue> } };

function toValue(v: unknown): FsValue {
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
    return { mapValue: { fields: toFields(v as Record<string, unknown>) } };
  return { stringValue: String(v) };
}

function toFields(obj: Record<string, unknown>): Record<string, FsValue> {
  const fields: Record<string, FsValue> = {};
  for (const [k, val] of Object.entries(obj)) {
    if (val === undefined) continue;
    fields[k] = toValue(val);
  }
  return fields;
}

const docUrl = (path: string) =>
  `http://${FS}/v1/projects/${PROJECT}/databases/(default)/documents/${path}`;

// Create/overwrite a document.
export async function writeDoc(
  path: string,
  obj: Record<string, unknown>,
): Promise<void> {
  const res = await fetch(docUrl(path), {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ fields: toFields(obj) }),
  });
  if (!res.ok) {
    throw new Error(`writeDoc ${path} → ${res.status}: ${await res.text()}`);
  }
}

// Patch a single field on an existing document (leaves other fields intact).
export async function patchField(
  path: string,
  field: string,
  value: unknown,
): Promise<void> {
  const url = `${docUrl(path)}?updateMask.fieldPaths=${encodeURIComponent(field)}`;
  const res = await fetch(url, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ fields: { [field]: toValue(value) } }),
  });
  if (!res.ok) {
    throw new Error(`patchField ${path}.${field} → ${res.status}: ${await res.text()}`);
  }
}

export async function deleteDoc(path: string): Promise<void> {
  const res = await fetch(docUrl(path), { method: 'DELETE' });
  if (!res.ok) {
    throw new Error(`deleteDoc ${path} → ${res.status}: ${await res.text()}`);
  }
}

export const assetPath = (spaceID: string, assetID: string) =>
  `spaces/${spaceID}/ext/assetus/assets/${assetID}`;
