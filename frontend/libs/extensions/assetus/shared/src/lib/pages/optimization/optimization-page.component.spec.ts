import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { ASSET_SERVICE } from '@sneat/extension-assetus-contract';
import { spacePageTestProviders } from '../../../testing/test-providers';
import { OptimizationPageComponent } from './optimization-page.component';

// Render spec for the OptimizationPageComponent. The page extends
// SpaceBaseComponent and reads expiring documents via AssetService, so the
// standard Sneat DI chain plus an ASSET_SERVICE mock must resolve for it to
// create and render its "Renewals" card.
describe('OptimizationPageComponent', () => {
  beforeEach(() =>
    TestBed.configureTestingModule({
      imports: [OptimizationPageComponent],
      providers: [
        ...spacePageTestProviders(),
        {
          provide: ASSET_SERVICE,
          useValue: {
            listExpiringDocuments: () => of({ documents: [] }),
          },
        },
      ],
    }),
  );

  it('creates and renders the renewals page', () => {
    const fixture = TestBed.createComponent(OptimizationPageComponent);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    expect(fixture.componentInstance).toBeTruthy();
    expect(host.querySelector('ion-title')?.textContent).toContain('Renewals');
  });
});
