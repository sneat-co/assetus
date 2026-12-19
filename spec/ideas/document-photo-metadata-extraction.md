---
format: https://specscore.org/idea-specification
status: Draft
---

# Idea: Document Photo Metadata Extraction

**Status:** Draft
**Date:** 2026-07-25
**Owner:** alex
**Promotes To:** —
**Supersedes:** —
**Related Ideas:** —

## Problem Statement

How might we let a family member photograph or upload an important document in
SneatBot and turn it into a nearly complete Assetus document record—without
making them transcribe a document number, issuer, country, issue date, and
expiry date, and without silently trusting uncertain OCR output?

## Context

Assetus already models documents as space-owned assets with typed metadata.
SneatBot now has a manual, metadata-first document flow that covers passports,
ID cards, driving licences, insurance, home/life policies, warranties, birth
certificates, and marriage certificates. The approved portfolio idea
`sneat-co/backstage/spec/ideas/assetus-documents.md` describes attachments and a
future OCR/AI phase, but deliberately deferred extraction. This Idea activates
and narrows that future phase to one channel and outcome: a Telegram photo or
PDF becomes a user-reviewed proposal for the existing document-asset fields.

Document images contain high-risk personal data. Telegram download URLs are not
durable storage, OCR can confuse characters and dates, and some providers retain
inputs by default. The pipeline therefore needs explicit storage, privacy,
confidence, review, and deletion rules rather than a synchronous "send image to
AI and save whatever comes back" handler.

## Recommended Direction

Build a provider-neutral, asynchronous extraction pipeline and initially back it
with a managed third-party document API. Evaluate general document providers
such as Google Document AI, AWS Textract, and Azure AI Document Intelligence,
and include one identity-document specialist in the spike when MRZ/passport
coverage matters. Select on measured field accuracy, supported countries and
document types, EU processing/data residency, contractual retention, deletion,
latency, availability, and price—not on demo output alone.

The bot flow:

1. The member chooses **Add document → Scan photo or PDF** and sends a Telegram
   photo or file. Manual entry remains available throughout.
2. The bot immediately downloads the original with size/type limits, computes a
   content hash, and writes it to a short-lived encrypted quarantine object.
   It creates an idempotent extraction job and acknowledges receipt.
3. A worker virus-checks the upload, calls the selected OCR/document provider,
   and stores only normalized candidate fields plus per-field confidence and
   source coordinates. Provider payloads and document text must not enter
   application logs.
4. A normalizer maps provider output to the existing Assetus schema:
   `type`, `name`, `number`, `countryID`, `issuedBy`, `issuedOn`, `expiresOn`,
   and relevant policy/warranty fields. It preserves the raw provider value as
   provenance but never writes candidates directly to an asset.
5. SneatBot edits the progress message into a review card. High-confidence
   fields are prefilled, low-confidence or schema-required fields are called
   out, and every value can be corrected. The member explicitly confirms
   before `CreateAsset` or `UpdateAsset`.
6. The system records provider/model version and accepted/corrected/rejected
   field outcomes for quality measurement, without retaining sensitive values
   in analytics. The quarantine object is deleted after confirmation,
   cancellation, or a short expiry unless the member separately chooses to
   keep the image as an Assetus attachment.

Keep three application ports separate: `DocumentCaptureStore` for short-lived
bytes, `DocumentExtractionService` for provider-agnostic jobs/results, and the
existing Assetus asset service for the confirmed write. Webhooks should be
authenticated and idempotent; polling is an acceptable first implementation if
the provider lacks webhooks. Failed or slow extraction falls back to the same
manual wizard with no lost progress.

A concrete delivery sequence is: anonymized provider spike → normalized result
contract and fixtures → quarantine storage and cleanup → async job worker →
SneatBot upload/progress/review UX → metrics and retention audit → limited
family-space rollout. The provider adapter belongs behind the application
boundary so it can be replaced without changing bot callbacks or Assetus data.

## Alternatives Considered

- **Build OCR and document classification in-house.** Rejected for the initial
  version: training, country coverage, MRZ parsing, operational quality, and
  security review are disproportionate to this feature. A third-party API is
  the intended starting point.
- **Use a general-purpose multimodal LLM alone.** Useful as a normalization or
  fallback experiment, but rejected as the sole extractor because deterministic
  field locations, confidence, document-specific parsers, retention controls,
  and repeatable evaluation matter.
- **Run extraction synchronously inside the Telegram webhook.** Rejected because
  provider latency/retries would exceed webhook budgets and make duplicate
  updates unsafe.
- **Auto-create the asset when OCR succeeds.** Rejected because even plausible
  OCR mistakes in identity numbers or expiry dates are harmful. Extraction
  always creates a proposal; a person creates or updates the asset.
- **Store only Telegram's file identifier.** Rejected as the processing and
  retention contract. The service must download, protect, and deterministically
  delete the exact bytes it processed. A Telegram file ID may be retained only
  as non-authoritative provenance if policy permits.

## MVP Scope

A SneatBot member can upload one JPEG, PNG, or PDF for a passport, ID card,
driving licence, or insurance document; see extraction progress; review and edit
the proposed type, title, number, country, issuer, issue date, and expiry date;
and confirm creation of the space-owned document asset. One provider is enabled
behind a provider-neutral adapter. The system enforces membership, file limits,
idempotency, encrypted temporary storage, automatic cleanup, schema validation,
manual fallback, and field-level confidence/provenance. Success is measured by
extraction completion rate, median processing time, field accept/edit/reject
rate, and confirmed-document completion time versus manual entry.

## Not Doing (and Why)

- Authenticity, forgery, sanctions, or identity verification—the feature
  transcribes metadata; it does not assert that a document or person is genuine
- Face matching or biometric processing—unnecessary and materially increases
  privacy/compliance risk
- Silent writes or automatic replacement of existing metadata—human confirmation
  is the source-of-truth boundary
- Bulk document ingestion, email import, or multi-document splitting—single
  upload keeps the first quality and recovery loop understandable
- Full attachment vault semantics—retaining the original is a separate explicit
  choice owned by the Assetus attachment feature
- Search over extracted text—the current bot milestone explicitly excludes search
- Comprehensive global coverage at launch—expand document/country support only
  after the evaluation set demonstrates acceptable accuracy

## Key Assumptions to Validate

| Tier | Assumption | How to validate |
|------|------------|-----------------|
| Must-be-true | At least one provider meets the required privacy/retention terms and produces reliable structured output for the first document set. | Security/legal review plus a blinded 100-document evaluation across representative countries and image quality. |
| Must-be-true | The existing Assetus document schema can represent the normalized values without provider-specific fields leaking into the aggregate. | Map every evaluation response to the current document type schema; log schema gaps as design issues. |
| Must-be-true | Temporary capture and deletion can be made deterministic despite retries and abandoned bot sessions. | Exercise upload, duplicate webhook, timeout, cancellation, job failure, confirmation, and cleanup-expiry tests. |
| Should-be-true | Review-and-correct is materially faster than the manual metadata wizard. | Compare median completion time and corrections with manual entry in the limited rollout. |
| Should-be-true | Field confidence is calibrated well enough to focus attention on likely errors. | Plot confidence bands against field correctness; set display thresholds from measured precision, not provider defaults. |
| Might-be-true | A specialist identity provider materially outperforms a general document provider enough to justify routing by document class. | Run both on the same identity subset and compare accuracy, latency, cost, and operational complexity. |

## SpecScore Integration

- **New Feature this would create:** `assetus-document-photo-extraction`—secure
  capture, async provider adapter, normalization/provenance, and SneatBot review.
- **Existing Features affected:** Assetus document assets and type schemas,
  Assetus file attachments, Assetus mobile capture, and SneatBot's assets wizard.
- **Dependencies:** space membership authorization; encrypted object storage with
  lifecycle deletion; background jobs; one contracted extraction provider; the
  existing Assetus create/update application boundary.

## Open Questions

- Which provider and processing region wins the accuracy/privacy/cost spike?
- What is the maximum acceptable retention period for abandoned captures?
- Should front and back images be one job in the first version or a follow-up?
- Which countries and languages define the launch evaluation set?
- Do we retain redacted thumbnails for the review card, or stream them from the
  quarantine store and delete them with the original?

---
*This document follows the https://specscore.org/idea-specification*
