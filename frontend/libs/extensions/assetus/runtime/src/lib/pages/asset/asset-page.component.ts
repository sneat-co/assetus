import { Component, computed, inject, signal } from '@angular/core';
import {
  IonBackButton,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonIcon,
  IonItem,
  IonLabel,
  IonList,
  IonTitle,
  IonToolbar,
} from '@ionic/angular';
import { SpaceServiceModule } from '@sneat/space-services';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { combineLatest, Subscription } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import {
  ASSET_SERVICE,
  categoryOptions,
  conditionOptions,
  IAssetDbo,
  IAssetService,
  visibilityOptions,
} from '@sneat/extension-assetus-contract';
import { AssetHistoryTimelineComponent } from '../../components/asset-history-timeline/asset-history-timeline.component';
import { AssetImageGalleryComponent } from '../../components/asset-image-gallery/asset-image-gallery.component';

// Read-only asset detail page (route `asset/:assetID`). Reads the asset live
// from Firestore via AssetService.watchAssetByID(space, id) so it auto-refreshes
// on any change. Displays the asset fields read-only, hosts the history timeline
// and an Edit button that navigates to the manage page (`asset/:assetID/edit`).
@Component({
  selector: 'assetus-asset-page',
  templateUrl: './asset-page.component.html',
  imports: [
    SpaceServiceModule,
    AssetHistoryTimelineComponent,
    AssetImageGalleryComponent,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonBackButton,
    IonButton,
    IonIcon,
    IonContent,
    IonList,
    IonItem,
    IonLabel,
  ],
  providers: [
    { provide: ClassName, useValue: 'AssetPageComponent' },
    SpaceComponentBaseParams,
  ],
})
export class AssetPageComponent extends SpaceBaseComponent {
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);

  protected readonly $assetID = signal<string | undefined>(undefined);
  protected readonly $asset = signal<IAssetDbo | undefined>(undefined);

  // Human labels for the enum values shown on the read-only view.
  protected readonly $categoryLabel = computed(() =>
    this.labelFor(categoryOptions, this.$asset()?.category),
  );
  protected readonly $conditionLabel = computed(() =>
    this.labelFor(conditionOptions, this.$asset()?.condition),
  );
  protected readonly $visibilityLabel = computed(() =>
    this.labelFor(visibilityOptions, this.$asset()?.visibility),
  );

  private assetSub?: Subscription;

  constructor() {
    super();
    // Load once BOTH the route param and the space context are ready. Keying off
    // paramMap alone races the space on a cold navigation (e.g. the redirect
    // straight after create), leaving loadAsset to bail on a missing space and
    // never retry — a blank details page. spaceIDChanged$ gates that away.
    combineLatest([this.route.paramMap, this.spaceIDChanged$])
      .pipe(takeUntil(this.destroyed$))
      .subscribe(([params, spaceID]) => {
        const assetID = params.get('assetID') ?? undefined;
        this.$assetID.set(assetID);
        if (spaceID) {
          this.loadAsset(assetID);
        }
      });
  }

  private labelFor(
    opts: readonly { value: string; label: string }[],
    value?: string,
  ): string {
    return opts.find((o) => o.value === value)?.label ?? value ?? '';
  }

  private loadAsset(assetID?: string): void {
    if (!assetID || !this.space?.id) {
      return;
    }
    // Live read from Firestore: re-applies the asset on every change so the page
    // auto-refreshes (edit, transfer, external edit) — consistent with the live
    // assets list. Re-subscribing replaces any prior subscription.
    this.assetSub?.unsubscribe();
    this.assetSub = this.assetService
      .watchAssetByID(this.space, assetID)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (ctx) => {
          if (ctx.dbo) {
            this.applyAsset(ctx.dbo);
          }
        },
        error: this.errorLogger.logErrorHandler('Failed to load asset'),
      });
  }

  private applyAsset(asset: IAssetDbo): void {
    this.$asset.set(asset);
  }

  protected edit(): void {
    const assetID = this.$assetID();
    if (!assetID) {
      return;
    }
    this.navigateForwardToSpacePage(`asset/${assetID}/edit`).catch(
      this.errorLogger.logErrorHandler('Failed to navigate to edit asset'),
    );
  }
}
