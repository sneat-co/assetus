import { TestBed } from '@angular/core/testing';
import { WritableSignal } from '@angular/core';
import { EMPTY } from 'rxjs';
import { ASSET_SERVICE } from '@sneat/extension-assetus-contract';
import { spacePageTestProviders } from '../../../../testing/test-providers';
import { AssetAddValuableComponent } from './asset-add-valuable.component';

// Render + logic spec for AssetAddValuableComponent — focused on the
// type -> extra mapping (appraisedValue number+currency -> IMoney) since
// that's the non-trivial logic this form adds.
describe('AssetAddValuableComponent', () => {
  let fixture: ReturnType<
    typeof TestBed.createComponent<AssetAddValuableComponent>
  >;
  let component: AssetAddValuableComponent;
  let createAsset: ReturnType<typeof vi.fn>;

  const seedSpace = (id = 's1'): void => {
    (
      component as unknown as { $spaceRef: WritableSignal<{ id: string }> }
    ).$spaceRef.set({ id });
  };

  beforeEach(() => {
    createAsset = vi.fn().mockReturnValue(EMPTY);
    TestBed.configureTestingModule({
      imports: [AssetAddValuableComponent],
      providers: [
        ...spacePageTestProviders(),
        { provide: ASSET_SERVICE, useValue: { createAsset } },
      ],
    });
    fixture = TestBed.createComponent(AssetAddValuableComponent);
    component = fixture.componentInstance;
  });

  it('creates', () => {
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  it('canSubmit is false until a kind is picked and a space is present', () => {
    expect(
      (component as unknown as { canSubmit: boolean }).canSubmit,
    ).toBeFalsy();
  });

  it('defaultName falls back to material, then to the kind title', () => {
    const c = component as unknown as {
      valuableType: string;
      material: string;
      defaultName(): string;
    };
    c.valuableType = 'jewelry';
    expect(c.defaultName()).toBe('Jewelry');
    c.material = '18k gold';
    expect(c.defaultName()).toBe('18k gold');
  });

  it('submitValuableForm throws when there is no valuable type', () => {
    seedSpace();
    expect(() =>
      (
        component as unknown as { submitValuableForm(): void }
      ).submitValuableForm(),
    ).toThrow();
  });

  it('submitValuableForm maps appraisedValue number+currency into IMoney and creates the asset', () => {
    seedSpace();
    (component as unknown as { valuableType: string }).valuableType = 'jewelry';
    (component as unknown as { material: string }).material = '18k gold';
    (component as unknown as { appraisedValue: number }).appraisedValue = 5000;
    (component as unknown as { appraisedCurrency: string }).appraisedCurrency =
      'EUR';
    (component as unknown as { appraisalDate: string }).appraisalDate =
      '2026-01-15';
    (
      component as unknown as { submitValuableForm(): void }
    ).submitValuableForm();

    expect(createAsset).toHaveBeenCalledOnce();
    const request = createAsset.mock.calls[0][0] as {
      category: string;
      type: string;
      extraType: string;
      extra: {
        material: string;
        appraisedValue: { value: number; currency: string };
        appraisalDate: string;
      };
    };
    expect(request.category).toBe('valuables');
    expect(request.type).toBe('jewelry');
    expect(request.extraType).toBe('valuable');
    expect(request.extra.material).toBe('18k gold');
    expect(request.extra.appraisedValue).toEqual({
      value: 5000,
      currency: 'EUR',
    });
    expect(request.extra.appraisalDate).toBe('2026-01-15');
  });

  it('submitValuableForm omits appraisedValue when no number was entered', () => {
    seedSpace();
    (component as unknown as { valuableType: string }).valuableType = 'watch';
    (component as unknown as { material: string }).material = 'steel';
    (
      component as unknown as { submitValuableForm(): void }
    ).submitValuableForm();
    const request = createAsset.mock.calls[0][0] as {
      extra: { appraisedValue?: unknown };
    };
    expect(request.extra.appraisedValue).toBeUndefined();
  });
});
