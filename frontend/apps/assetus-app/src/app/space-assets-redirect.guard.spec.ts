import { TestBed } from '@angular/core/testing';
import { provideRouter, UrlTree } from '@angular/router';
import { of } from 'rxjs';
import { SneatUserService } from '@sneat/auth-core';
import { clearCurrentSpace, writeCurrentSpace } from '@sneat/core';
import { spaceAssetsRedirectGuard } from './space-assets-redirect.guard';

// Exercises the three branches of the /assets redirect guard: remembered active
// space, family-space fallback, and no-space fall-through.
describe('spaceAssetsRedirectGuard', () => {
  afterEach(() => clearCurrentSpace());

  const setup = (userState: unknown): void => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: SneatUserService, useValue: { userState: of(userState) } },
      ],
    });
  };

  const invoke = (): Promise<boolean | UrlTree> =>
    TestBed.runInInjectionContext(() =>
      (spaceAssetsRedirectGuard as (r: unknown, s: unknown) => unknown)({}, {}),
    ) as Promise<boolean | UrlTree>;

  it('redirects to the remembered active space assets', async () => {
    writeCurrentSpace({ id: 's1', type: 'family' });
    setup({ status: 'authenticated', record: {} });
    const result = await invoke();
    expect((result as UrlTree).toString()).toBe('/space/family/s1/assets');
  });

  it('redirects to the family space assets when no active space', async () => {
    clearCurrentSpace();
    setup({
      status: 'authenticated',
      record: { spaces: { fam1: { type: 'family', title: 'Fam' } } },
    });
    const result = await invoke();
    expect((result as UrlTree).toString()).toBe('/space/family/fam1/assets');
  });

  it('falls through (true) when the user has no family space', async () => {
    clearCurrentSpace();
    setup({
      status: 'authenticated',
      record: { spaces: { p1: { type: 'private', title: 'Priv' } } },
    });
    const result = await invoke();
    expect(result).toBe(true);
  });
});
