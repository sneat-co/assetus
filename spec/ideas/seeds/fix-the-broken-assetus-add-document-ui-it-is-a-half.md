---
captured_by: specstudio:ideate
status: queued
---
# Fix the broken assetus add-document UI — it is a half-migrated copy of the vehicle component, so no AssetDocumentExtra fields are wired into the form

Found while studying assetus code on 2026-06-30 (reconciling the assetus-documents idea in backstage).

The data model for document-assets is complete (BE `const4assetus`/`extras4assetus` + TS contract), but the **create-a-document UI is broken**:
- `frontend/libs/extensions/assetus/.../asset-add/asset-add-document/asset-add-document.component.ts` is a copy of the vehicle component: `documentTypes` is `[car, motorbike, boat]`, the property is typed `AssetVehicleType`, the template says 'New vehicle'/'Add vehicle' and only renders a 'Taxed till' field, and submit throws `'no vehicleType'`.
- It does correctly set `category:'document'` + `extraType:'document'`, but none of the real `IAssetDocumentExtra` fields (`docType`/`number`/`countryID`/`issuedOn`/`expiresOn`) are wired into any form.
- `document` is not offered as a selectable category in the `new-asset-page` wizard (only `vehicles` and `dwelling`), though the component is imported.

Fix: wire the form to `IAssetDocumentExtra` + `docTypeSchema()` (per-doc-type required/excluded fields, incl. the 'other' fallback requiring a title) and add 'document' to the new-asset wizard. Relates to the backstage `assetus-documents` idea (files + OCR extraction will later populate these same fields).
