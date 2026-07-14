import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { ASSET_SERVICE } from '@sneat/extension-assetus-contract';
import { SpaceNavService, SpaceServiceModule } from '@sneat/space-services';
import { spacePageTestProviders } from '../../../testing/test-providers';
import { VehiclesPageComponent } from './vehicles-page.component';

describe('VehiclesPageComponent', () => {
  beforeEach(() =>
    TestBed.configureTestingModule({
      imports: [VehiclesPageComponent],
      providers: [
        ...spacePageTestProviders(),
        {
          provide: ASSET_SERVICE,
          useValue: { watchAssets: vi.fn(() => of([])), removeAsset: vi.fn() },
        },
        {
          provide: SpaceNavService,
          useValue: {
            navigateForwardToSpacePage: vi.fn(() => Promise.resolve(true)),
          },
        },
      ],
    }),
  );

  it('renders the tailored vehicle list with its page-level providers', () => {
    const fixture = TestBed.createComponent(VehiclesPageComponent);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.querySelector('ion-title')?.textContent).toContain('Vehicles');
    expect(host.querySelector('assetus-assets-list')).toBeTruthy();
  });

  it('declares the SpaceService provider module required at route activation', () => {
    const dependencies = (
      VehiclesPageComponent as unknown as {
        ɵcmp: { dependencies: unknown[] };
      }
    ).ɵcmp.dependencies;

    expect(dependencies).toContain(SpaceServiceModule);
  });
});
