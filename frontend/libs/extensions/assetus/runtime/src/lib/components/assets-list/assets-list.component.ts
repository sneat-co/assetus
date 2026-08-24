import {
  Component,
  OnChanges,
  OnDestroy,
  SimpleChanges,
  inject,
  input
} from '@angular/core';
import {
  IonBadge,
  IonButton,
  IonButtons,
  IonIcon,
  IonItem,
  IonLabel,
  IonSpinner,
  ModalController,
} from '@ionic/angular';
import { IIdAndBrief } from '@sneat/core';
import {
  ASSET_SERVICE,
  AssetCategory,
  IAssetDbo,
  IAssetService,
} from '@sneat/extension-assetus-contract';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import { ISpaceContext } from '@sneat/space-models';
import { SpaceNavService } from '@sneat/space-services';
import { MileAgeDialogComponent } from '../mileage-dialog/mileage-dialog.component';
import { Subscription } from 'rxjs';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-assets-list',
  templateUrl: './assets-list.component.html',
  providers: [ModalController],
  imports: [
    IonItem,
    IonSpinner,
    IonLabel,
    IonButton,
    IonIcon,
    IonBadge,
    IonButtons,
  ],
})
export class AssetsListComponent implements OnChanges, OnDestroy {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);
  private readonly spaceNavService = inject(SpaceNavService);
  private readonly modalCtrl = inject(ModalController);

  protected assets?: IIdAndBrief<IAssetDbo>[];
  protected mileAgeAsset?: IIdAndBrief<IAssetDbo>;

  readonly allAssets = input<IIdAndBrief<IAssetDbo>[]>();
  readonly space = input.required<ISpaceContext | undefined>();
  readonly assetType = input<AssetCategory>();
  readonly filter = input('');

  readonly sorter = input<(a: IIdAndBrief<IAssetDbo>, b: IIdAndBrief<IAssetDbo>) => number>(() => {
    return 0;
});

  protected deletingIDs: string[] = [];
  private assetsSub?: Subscription;
  private watchedAssets?: IIdAndBrief<IAssetDbo>[];

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['space'] || changes['allAssets']) {
      this.watchAssetsIfNeeded();
    }
    this.applyFilter();
  }

  ngOnDestroy(): void {
    this.assetsSub?.unsubscribe();
  }

  private watchAssetsIfNeeded(): void {
    this.assetsSub?.unsubscribe();
    this.assetsSub = undefined;
    if (this.allAssets() !== undefined) {
      return;
    }
    const space = this.space();
    if (!space?.id) {
      this.watchedAssets = undefined;
      this.assets = undefined;
      return;
    }
    this.assetsSub = this.assetService.watchAssets(space.id).subscribe({
      next: (assets) => {
        this.watchedAssets = assets.map(({ id, dbo }) => ({ id, brief: dbo }));
        this.applyFilter();
      },
      error: (err) => {
        this.assets = [];
        this.errorLogger.logError(err, 'failed to watch assets');
      },
    });
  }

  private applyFilter(): void {
    const allAssets = this.allAssets() ?? this.watchedAssets;
    const { assetType: assetTypeInput, filter: filterInput } = this;
    const assetType = assetTypeInput();
    const filter = filterInput();
    if (!allAssets) {
      this.assets = undefined;
      return;
    }
    if (!allAssets.length) {
      this.assets = [];
      return;
    }
    const f = filter?.toLowerCase();
    if (!allAssets || (!filter && !assetType)) {
      this.assets = [...allAssets];
    } else {
      this.assets = allAssets?.filter(
        (asset) =>
          (!assetType || asset?.brief?.category === assetType) &&
          (!filter || this.assetSearchText(asset).includes(f)),
      );
    }
    this.assets = this.assets
      ? [...this.assets].sort(this.sorter())
      : this.assets;
  }

  protected dwellingAddress(asset: IIdAndBrief<IAssetDbo>): string {
    const address = asset.brief.extra?.['address'];
    if (typeof address === 'string') {
      return address;
    }
    if (!address || typeof address !== 'object') {
      return '';
    }
    const typedAddress = address as Record<string, unknown>;
    return ['lines', 'city', 'state', 'zipCode', 'countryID']
      .map((field) => typedAddress[field])
      .filter((value): value is string => typeof value === 'string' && !!value)
      .join(', ');
  }

  private assetSearchText(asset: IIdAndBrief<IAssetDbo>): string {
    const extra = asset.brief.extra;
    return [
      asset.brief.name,
      extra?.['make'],
      extra?.['model'],
      extra?.['regNumber'],
      this.dwellingAddress(asset),
    ]
      .filter((value): value is string => typeof value === 'string')
      .join(' ')
      .toLowerCase();
  }

  protected goAsset(asset: IIdAndBrief<IAssetDbo>): void {
    if (!asset) {
      return;
    }
    const space = this.space();
    if (!space) {
      this.errorLogger.logError(
        'can not navigate to asset page without team context',
      );
      return;
    }
    this.spaceNavService
      .navigateForwardToSpacePage(space, `asset/${asset.id}`, {
        state: { asset },
      })
      .catch(
        this.errorLogger.logErrorHandler('failed to navigate to asset page'),
      );
  }

  protected delete(event: Event, asset: IIdAndBrief<IAssetDbo>): void {
    event.stopPropagation();
    event.preventDefault();
    const { id, brief } = asset;
    this.deletingIDs.push(id);
    const deleteCompleted = () =>
      (this.deletingIDs = this.deletingIDs.filter((v) => v !== id));
    setTimeout(() => {
      if (
        !confirm(
          `Are you sure you want to delete this asset?

       ID: ${id}
       Title: ${brief?.name}

       This operation can not be undone.`,
        )
      ) {
        deleteCompleted();
        return;
      }
      this.assetService
        .removeAsset({ spaceID: this.space()?.id || '', assetID: asset.id })
        .subscribe({
          next: () => {
            this.assets = this.assets?.filter((a) => a.id !== id);
          },
          error: this.errorLogger.logErrorHandler(
            'failed to delete an asset with ID=' + id,
          ),
          complete: deleteCompleted,
        });
    }, 1);
  }

  protected async addNewMilesAndFuel(
    event: Event,
    asset: IIdAndBrief<IAssetDbo>,
  ) {
    event.stopPropagation();
    event.preventDefault();

    const modal = await this.modalCtrl.create({
      component: MileAgeDialogComponent,
      componentProps: { asset },
    });
    await modal.present();
  }
}
