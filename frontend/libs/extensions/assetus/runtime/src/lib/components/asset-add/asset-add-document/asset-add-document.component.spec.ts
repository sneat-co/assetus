import { TestBed } from '@angular/core/testing';
import { WritableSignal } from '@angular/core';
import { EMPTY, of } from 'rxjs';
import { ASSET_SERVICE } from '@sneat/extension-assetus-contract';
import { spacePageTestProviders } from '../../../../testing/test-providers';
import { AssetAddDocumentComponent } from './asset-add-document.component';

// Render + logic spec for AssetAddDocumentComponent — creates a `document`
// asset with the typed IAssetDocumentExtra driven by docTypeSchema().
describe('AssetAddDocumentComponent', () => {
  let fixture: ReturnType<
    typeof TestBed.createComponent<AssetAddDocumentComponent>
  >;
  let component: AssetAddDocumentComponent;
  let createAsset: ReturnType<typeof vi.fn>;

  // Internal shape exposed for the tests (the members are protected on the class).
  type Internals = {
    documentType?: string;
    number: string;
    validTill: string;
    issuedOn: string;
    docTitle: string;
    countryIso2: string;
    issuedBy: string;
    isSubmitting: boolean;
    canSubmit: boolean;
    isExcluded(f: string): boolean;
    isRequired(f: string): boolean;
    onDocumentTypeChanged(): void;
    submitDocumentForm(): void;
    formatDate(v?: string | string[] | null): string;
    $spaceRef: WritableSignal<{ id: string }>;
  };
  const internals = (): Internals => component as unknown as Internals;

  const seedSpace = (id = 's1'): void => {
    internals().$spaceRef.set({ id });
  };

  beforeEach(() => {
    createAsset = vi.fn().mockReturnValue(EMPTY);
    const watchAssets = vi
      .fn()
      .mockReturnValue(
        of([{ id: 'veh1', dbo: { category: 'vehicles', title: 'My Car' } }]),
      );
    TestBed.configureTestingModule({
      imports: [AssetAddDocumentComponent],
      providers: [
        ...spacePageTestProviders(),
        { provide: ASSET_SERVICE, useValue: { createAsset, watchAssets } },
      ],
    });
    fixture = TestBed.createComponent(AssetAddDocumentComponent);
    component = fixture.componentInstance;
  });

  it('creates and renders the type picker', () => {
    seedSpace();
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  it('submitDocumentForm throws when there is no document type', () => {
    seedSpace();
    expect(() => internals().submitDocumentForm()).toThrow();
  });

  it('creates a driving-licence document with the typed extra', () => {
    seedSpace();
    const c = internals();
    c.documentType = 'driving_license';
    c.number = 'DL-123';
    c.validTill = '2030-01-01';
    c.submitDocumentForm();
    expect(createAsset).toHaveBeenCalledOnce();
    expect(c.isSubmitting).toBe(true);
    const req = createAsset.mock.calls[0][0] as {
      category: string;
      extraType: string;
      type: string;
      status: string;
      extra: { docType: string; number: string; expiresOn?: string };
    };
    expect(req.category).toBe('document');
    expect(req.extraType).toBe('document');
    expect(req.type).toBe('driving_license');
    expect(req.status).toBe('active');
    expect(req.extra.docType).toBe('driving_license');
    expect(req.extra.number).toBe('DL-123');
    expect(req.extra.expiresOn).toBe('2030-01-01');
  });

  it('insurance requires number + validity, links the vehicle, then submits', () => {
    seedSpace();
    const c = internals() as ReturnType<typeof internals> & {
      onDocumentTypeChanged(): void;
      coverableItems: { id: string; title: string }[];
      coveredAssetID: string;
    };
    c.documentType = 'insurance';
    // selecting insurance loads the space's vehicles for the covered-asset picker
    c.onDocumentTypeChanged();
    expect(c.coverableItems.length).toBe(1);
    expect(c.coverableItems[0].id).toBe('veh1');
    expect(c.isRequired('number')).toBe(true);
    expect(c.isRequired('validTill')).toBe(true);
    expect(c.canSubmit).toBe(false);
    c.number = 'POL-9';
    c.validTill = '2027-01-01';
    c.coveredAssetID = 'veh1';
    expect(c.canSubmit).toBe(true);
    c.submitDocumentForm();
    const req = createAsset.mock.calls[0][0] as {
      name: string;
      type: string;
      extra: {
        expiresOn?: string;
        coversAssetID?: string;
        insuredAssetID?: string;
      };
    };
    expect(req.type).toBe('insurance');
    expect(req.extra.expiresOn).toBe('2027-01-01');
    expect(req.extra.coversAssetID).toBe('veh1');
    expect(req.extra.insuredAssetID).toBe('veh1');
    // default title derives from the type label + number when no title is given
    expect(req.name).toContain('POL-9');
  });

  it('excludes validity for a certificate (expiresOn omitted)', () => {
    seedSpace();
    const c = internals();
    c.documentType = 'marriage_cert';
    expect(c.isExcluded('validTill')).toBe(true);
    c.number = 'M-1';
    c.issuedOn = '2020-05-05';
    c.validTill = '2030-01-01'; // present in state but excluded → must not be sent
    c.submitDocumentForm();
    const req = createAsset.mock.calls[0][0] as {
      extra: { expiresOn?: string; issuedOn?: string };
    };
    expect(req.extra.expiresOn).toBeUndefined();
    expect(req.extra.issuedOn).toBe('2020-05-05');
  });

  it('formatDate returns an empty string for a missing value', () => {
    expect(internals().formatDate(undefined)).toBe('');
  });

  it('formatDate returns an empty string for an array value', () => {
    expect(internals().formatDate(['2026-03-15'])).toBe('');
  });

  it('formatDate formats an ISO date', () => {
    expect(internals().formatDate('2026-03-15')).toContain('2026');
  });
});
