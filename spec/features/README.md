---
format: https://specscore.org/features-index-specification
---

# Features

Feature specifications for this project.

## Index

| Feature | Status | Description |
|---------|--------|-------------|
| [Unified Assetus Data Model](unified-assetus-data-model/README.md) | Approved | Reconcile the legacy rich-registry Assetus and the MVP ownership-core into a single superset backend data model (enums, record, typed extras, relationships, multi-space, member info), so legacy capabilities are all representable and the legacy directories can be retired with zero functionality lost. |
| [Assetus Frontend Port](assetus-frontend-port/README.md) | Approved | Port the legacy Assetus Angular frontend — the `core` DTOs, the ~19 `components`, and the pages — into `assetus/frontend` (the new MVP-shaped Angular workspace), adapting them onto the existing MVP frontend so the migrated DTOs reach **parity with the unified backend model** (`unified-assetus-data-model`) and **no legacy frontend functionality is lost**. This is the frontend sibling of the backend `unified-assetus-data-model` Feature, recorded there as the deferred frontend-port and the equivalent ≥80% coverage bar. |

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/features-index-specification*
