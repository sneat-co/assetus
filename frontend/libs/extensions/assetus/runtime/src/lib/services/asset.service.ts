import { Injectable, inject } from '@angular/core';
import {
  Firestore,
  CollectionReference,
  DocumentData,
  DocumentReference,
  Query,
  Timestamp,
  collection,
  doc,
  onSnapshot,
  orderBy,
  query,
} from 'firebase/firestore';
import { SneatApiService } from '@sneat/api';
import { ISpaceContext } from '@sneat/space-models';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import {
  IAssetContext,
  IAssetApplianceExtra,
  IAssetDbo,
  IAssetDocumentExtra,
  IAssetElectronicsExtra,
  IAssetUtilityExtra,
  IAssetVehicleExtra,
  AssetDocumentType,
  IExpiringDocumentsResponse,
  IHistoryEvent,
  IIdAndAssetDbo,
  IInsuranceForAssetResponse,
  IRenewalItem,
  IRenewalsResponse,
  IReQuoteBundle,
  ICreateVehicleRecordRequest,
  ICreateVehicleRecordResponse,
  IAssetHistoryResponse,
  IAssetResponse,
  ICreateAssetRequest,
  IRecordHistoryEventRequest,
  IRemoveAssetRequest,
  ITransferAssetRequest,
  ITransferAssetResponse,
  IUpdateAssetRequest,
} from '@sneat/extension-assetus-contract';

// A history doc as stored in Firestore: identical to IHistoryEvent except
// occurredAt is a Firestore Timestamp (converted back to an ISO string when
// mapped). idField merges the doc id in as `id`.
type IRawHistoryEvent = Omit<IHistoryEvent, 'occurredAt'> & {
  occurredAt: Timestamp | string;
};

// All assetus backend endpoints live under the `assetus/` path on the shared
// sneat API (the SneatApiService prefixes the v0 base URL).
const api = (endpoint: string): string => `assetus/${endpoint}`;

// The modular `firebase/firestore` SDK has no `collectionData`/`docData`
// observable wrappers (those were rxfire helpers the old Angular Firebase
// integration re-exported), so this reimplements the same idField-merging
// behavior directly on top of `onSnapshot` — mirroring the pattern
// @sneat/api's own SneatFirestoreService uses.
function watchCollectionData<T>(
  ref: Query<DocumentData> | CollectionReference<DocumentData>,
  idField: string,
): Observable<T[]> {
  return new Observable<T[]>((subscriber) => {
    return onSnapshot(
      ref,
      (snapshot) => {
        subscriber.next(
          snapshot.docs.map(
            (d) => ({ ...(d.data() as object), [idField]: d.id }) as T,
          ),
        );
      },
      (err) => subscriber.error(err),
    );
  });
}

function watchDocData<T>(
  ref: DocumentReference<DocumentData>,
  idField: string,
): Observable<T> {
  return new Observable<T>((subscriber) => {
    return onSnapshot(
      ref,
      (snapshot) => {
        const data = snapshot.data();
        if (data) {
          subscriber.next({
            ...(data as object),
            [idField]: snapshot.id,
          } as T);
        }
      },
      (err) => subscriber.error(err),
    );
  });
}

@Injectable({ providedIn: 'root' })
export class AssetService {
  private readonly afs = inject(Firestore);
  private readonly sneatApiService = inject(SneatApiService);

  public createAsset(
    request: ICreateAssetRequest,
  ): Observable<IAssetResponse> {
    return this.sneatApiService.post<IAssetResponse>(
      api('create_asset'),
      request,
    );
  }

  public updateAsset(
    request: IUpdateAssetRequest,
  ): Observable<IAssetResponse> {
    return this.sneatApiService.post<IAssetResponse>(
      api('update_asset'),
      request,
    );
  }

  public removeAsset(request: IRemoveAssetRequest): Observable<void> {
    return this.sneatApiService.post<void>(api('remove_asset'), request);
  }

  public transferAsset(
    request: ITransferAssetRequest,
  ): Observable<ITransferAssetResponse> {
    return this.sneatApiService.post<ITransferAssetResponse>(
      api('transfer_asset'),
      request,
    );
  }

  public recordHistoryEvent(
    request: IRecordHistoryEventRequest,
  ): Observable<void> {
    return this.sneatApiService.post<void>(
      api('record_history_event'),
      request,
    );
  }

  // Live read of an asset's history straight from Firestore (bypasses the
  // backend/auth call). History docs live at the subcollection
  // spaces/{spaceID}/ext/assetus/assets/{assetID}/history; Firestore stores
  // occurredAt as a Timestamp, so it is converted back to an ISO string to
  // match IHistoryEvent (typed string) and the raw template render.
  public getHistory(
    spaceID: string,
    assetID: string,
  ): Observable<IAssetHistoryResponse> {
    const historyCol = collection(
      this.afs,
      'spaces',
      spaceID,
      'ext',
      'assetus',
      'assets',
      assetID,
      'history',
    ) as CollectionReference<IRawHistoryEvent>;
    return watchCollectionData<IRawHistoryEvent>(
      query(historyCol, orderBy('occurredAt', 'asc')),
      'id',
    ).pipe(
      map((docs) => ({
        assetID,
        events: docs.map((d): IHistoryEvent => {
          const { occurredAt, ...rest } = d;
          return {
            ...rest,
            occurredAt:
              occurredAt instanceof Timestamp
                ? occurredAt.toDate().toISOString()
                : occurredAt,
          };
        }),
      })),
    );
  }

  public addVehicleRecord(
    request: ICreateVehicleRecordRequest,
  ): Observable<ICreateVehicleRecordResponse> {
    return this.sneatApiService.post<ICreateVehicleRecordResponse>(
      api('create_vehicle_record'),
      request,
    );
  }

  // Live read of a space's assets straight from Firestore (reads the collection
  // directly rather than via HTTP). The backend writes assets to
  // spaces/{spaceID}/ext/assetus/assets/{assetID}.
  public watchAssets(spaceID: string): Observable<IIdAndAssetDbo[]> {
    return watchCollectionData<IAssetDbo>(
      this.assetsCollection(spaceID),
      'id',
    ).pipe(map((dbos) => dbos.map((dbo) => ({ id: dbo.id, dbo }))));
  }

  // Live watch of a single asset document, emitting an IAssetContext
  // ({ id, space, dbo }) on every change. Matches the legacy AssetService
  // watchAssetByID(space, id) signature exactly (it was the inherited
  // ModuleSpaceItemService.watchSpaceItemByIdWithSpaceRef) so consumers are a
  // drop-in repoint. Reads the doc at spaces/{spaceID}/ext/assetus/assets/{id}.
  public watchAssetByID(
    space: ISpaceContext,
    id: string,
  ): Observable<IAssetContext> {
    if (!space.id) {
      throw new Error('spaceID is required');
    }
    const assetDoc = doc(this.assetsCollection(space.id), id);
    return watchDocData<IAssetDbo>(assetDoc, 'id').pipe(
      map((dbo) => ({ space, id, dbo })),
    );
  }

  // --- ReQuoter / renewal read helpers --------------------------------------
  //
  // Live, derived from watchAssets (Firestore-direct) so they update reactively
  // and need no extra HTTP. They mirror the backend facade logic exactly (see
  // facade4assetus + docs/requoter-integration.md); the backend REST endpoints
  // (insurance_for_asset / expiring_documents / requote_bundle) serve the same
  // shapes to server-side consumers.

  public findInsuranceForAsset(
    spaceID: string,
    assetID: string,
  ): Observable<IInsuranceForAssetResponse> {
    return this.watchAssets(spaceID).pipe(
      map((items) => ({
        policies: items
          .filter((it) => isPolicyFor(it.dbo, assetID))
          .sort((a, b) => docExpiry(b.dbo).localeCompare(docExpiry(a.dbo)))
          .map((it) => ({ id: it.id, asset: it.dbo })),
      })),
    );
  }

  public listExpiringDocuments(
    spaceID: string,
    withinDays = 90,
  ): Observable<IExpiringDocumentsResponse> {
    const cutoff = new Date(Date.now() + withinDays * 86_400_000)
      .toISOString()
      .slice(0, 10);
    return this.watchAssets(spaceID).pipe(
      map((items) => ({
        documents: items
          .filter((it) => it.dbo.category === 'document')
          .map((it) => ({ it, exp: docExpiry(it.dbo) }))
          .filter((x) => x.exp !== '' && x.exp <= cutoff)
          .sort((a, b) => a.exp.localeCompare(b.exp))
          .map((x) => ({
            id: x.it.id,
            docType: x.it.dbo.type as AssetDocumentType | undefined,
            expiresOn: x.exp,
            asset: x.it.dbo,
          })),
      })),
    );
  }

  public getReQuoteBundle(
    spaceID: string,
    vehicleID: string,
  ): Observable<IReQuoteBundle> {
    return this.watchAssets(spaceID).pipe(
      map((items): IReQuoteBundle => {
        const vehicle = items.find(
          (it) => it.id === vehicleID && it.dbo.category === 'vehicles',
        );
        return {
          vehicle: vehicle
            ? { id: vehicle.id, asset: vehicle.dbo }
            : undefined,
          policies: items
            .filter((it) => isPolicyFor(it.dbo, vehicleID))
            .sort((a, b) => docExpiry(b.dbo).localeCompare(docExpiry(a.dbo)))
            .map((it) => ({ id: it.id, asset: it.dbo })),
          licences: items
            .filter((it) => it.dbo.type === 'driving_license')
            .map((it) => ({ id: it.id, asset: it.dbo })),
        };
      }),
    );
  }

  // All upcoming renewals across every asset type, soonest first, live —
  // mirrors the backend facade4assetus.ListRenewals collectRenewals logic.
  public getRenewals(
    spaceID: string,
    withinDays = 365,
  ): Observable<IRenewalsResponse> {
    const cutoff = new Date(Date.now() + withinDays * 86_400_000)
      .toISOString()
      .slice(0, 10);
    return this.watchAssets(spaceID).pipe(
      map((items) => ({
        renewals: items
          .flatMap((it) => renewalsForAsset(it.id, it.dbo))
          .filter((r) => r.dueOn !== '' && r.dueOn <= cutoff)
          .sort((a, b) => a.dueOn.localeCompare(b.dueOn)),
      })),
    );
  }

  private assetsCollection(spaceID: string): CollectionReference<IAssetDbo> {
    return collection(
      this.afs,
      'spaces',
      spaceID,
      'ext',
      'assetus',
      'assets',
    ) as CollectionReference<IAssetDbo>;
  }
}

// --- module-local helpers for the typed document extra ---

function docExtra(dbo: IAssetDbo): IAssetDocumentExtra | undefined {
  return dbo.category === 'document'
    ? (dbo.extra as IAssetDocumentExtra | undefined)
    : undefined;
}

function docExpiry(dbo: IAssetDbo): string {
  return docExtra(dbo)?.expiresOn ?? '';
}

function isPolicyFor(dbo: IAssetDbo, assetID: string): boolean {
  const covered =
    docExtra(dbo)?.coversAssetID ?? docExtra(dbo)?.insuredAssetID;
  return (
    (dbo.type === 'insurance' || dbo.type === 'home_insurance') &&
    covered === assetID
  );
}

// renewalsForAsset extracts every renewal/expiry date an asset carries, mirroring
// the backend facade4assetus collectRenewals.
function renewalsForAsset(id: string, dbo: IAssetDbo): IRenewalItem[] {
  const mk = (
    kind: string,
    dueOn: string | undefined,
    period: 'once' | 'yearly',
  ): IRenewalItem[] =>
    dueOn
      ? [{ assetID: id, assetName: dbo.name, category: dbo.category, kind, dueOn, period }]
      : [];

  switch (dbo.extraType) {
    case 'document': {
      const d = dbo.extra as IAssetDocumentExtra | undefined;
      const period =
        dbo.type === 'insurance' || dbo.type === 'home_insurance'
          ? 'yearly'
          : 'once';
      return mk(String(dbo.type ?? 'document'), d?.expiresOn, period);
    }
    case 'utility': {
      const u = dbo.extra as IAssetUtilityExtra | undefined;
      return [
        ...mk('utility', u?.renewalDate, 'yearly'),
        ...mk('contract', u?.contractEndsOn, 'once'),
      ];
    }
    case 'vehicle': {
      const v = dbo.extra as IAssetVehicleExtra | undefined;
      return [
        ...mk('nct', v?.nctExpires, 'yearly'),
        ...mk('tax', v?.taxExpires, 'yearly'),
        ...mk('service', v?.nextServiceDue, 'yearly'),
        ...mk('warranty', v?.warrantyExpiresOn, 'once'),
      ];
    }
    case 'appliance': {
      const a = dbo.extra as IAssetApplianceExtra | undefined;
      return [
        ...mk('warranty', a?.warrantyExpiresOn, 'once'),
        ...mk('service', a?.nextServiceDue, 'yearly'),
      ];
    }
    case 'electronics': {
      const e = dbo.extra as IAssetElectronicsExtra | undefined;
      return mk('warranty', e?.warrantyExpiresOn, 'once');
    }
    default:
      return [];
  }
}
