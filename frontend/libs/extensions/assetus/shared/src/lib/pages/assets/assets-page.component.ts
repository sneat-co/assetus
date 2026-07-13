import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonBadge,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonIcon,
  IonItem,
  IonLabel,
  IonList,
  IonListHeader,
  IonMenuButton,
  IonNote,
  IonSegment,
  IonSegmentButton,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { ContactusServicesModule } from '@sneat/extension-contactus-internal';
import { SpaceServiceModule } from '@sneat/space-services';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { takeUntil } from 'rxjs/operators';
import { Subscription } from 'rxjs';
import {
  ASSET_SERVICE,
  IAssetDbo,
  IAssetService,
} from '@sneat/extension-assetus-contract';

interface IAssetRow {
  id: string;
  dbo: IAssetDbo;
}

type AssetsFilter = 'active' | 'archived';

// Per-space assets list page (Task 8). Reads assets live via
// AssetService.watchAssets() and offers a "New asset" dialog. An Active/Archived
// segment filters out soft-archived assets (Task 10).
@Component({
  selector: 'assetus-assets-page',
  templateUrl: './assets-page.component.html',
  imports: [
    FormsModule,
    ContactusServicesModule,
    SpaceServiceModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonMenuButton,
    IonButton,
    IonIcon,
    IonContent,
    IonList,
    IonListHeader,
    IonItem,
    IonLabel,
    IonNote,
    IonBadge,
    IonSegment,
    IonSegmentButton,
  ],
  providers: [
    { provide: ClassName, useValue: 'AssetsPageComponent' },
    SpaceComponentBaseParams,
  ],
})
export class AssetsPageComponent extends SpaceBaseComponent {
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);

  protected readonly $assets = signal<IAssetRow[]>([]);
  protected readonly $filter = signal<AssetsFilter>('active');

  private assetsSub?: Subscription;

  constructor() {
    super();
    // Re-subscribe to the space's assets whenever the active space changes.
    this.spaceIDChanged$
      .pipe(takeUntil(this.destroyed$))
      .subscribe((spaceID) => this.watchAssets(spaceID));
  }

  protected get visibleAssets(): IAssetRow[] {
    const filter = this.$filter();
    return this.$assets().filter((a) =>
      filter === 'archived'
        ? a.dbo.status === 'archived'
        : a.dbo.status !== 'archived',
    );
  }

  protected setFilter(event: Event): void {
    const value = (event as CustomEvent).detail.value as AssetsFilter;
    this.$filter.set(value);
  }

  private watchAssets(spaceID?: string): void {
    this.assetsSub?.unsubscribe();
    if (!spaceID) {
      this.$assets.set([]);
      return;
    }
    this.assetsSub = this.assetService
      .watchAssets(spaceID)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (rows) => this.$assets.set(rows),
        error: this.errorLogger.logErrorHandler('Failed to watch assets'),
      });
  }

  protected goAsset(row: IAssetRow): void {
    this.navigateForwardToSpacePage(`asset/${row.id}`, {
      state: { asset: row.dbo, space: this.space },
    }).catch(this.errorLogger.logErrorHandler('Failed to navigate to asset'));
  }

  // Open the full-page "New asset" wizard (kind chooser → specialized form),
  // NOT a modal: the flow needs room for rich, type-specific forms (e.g. the
  // vehicle form's reg-number/VRN lookup) and may grow into a multi-step wizard.
  // Mirrors real-estates-page.goNew().
  protected newAsset(): void {
    this.navigateForwardToSpacePage('new-asset').catch(
      this.errorLogger.logErrorHandler('Failed to navigate to new asset page'),
    );
  }

  protected goVehicles(): void {
    this.navigateForwardToSpacePage('vehicles').catch(
      this.errorLogger.logErrorHandler('Failed to navigate to vehicles'),
    );
  }

  protected goProperties(): void {
    this.navigateForwardToSpacePage('real-estates').catch(
      this.errorLogger.logErrorHandler('Failed to navigate to properties'),
    );
  }
}
