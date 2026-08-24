import { Component, OnChanges, SimpleChanges, model } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { IonButton, IonCard } from '@ionic/angular';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import { timestamp } from '@sneat/dto';
import {
  AssetRealEstateType,
  IAssetDboBase,
  IAssetExtra,
  IAssetDwellingExtra,
} from '@sneat/extension-assetus-contract';
import {
  IAssetContext,
  IAssetDwellingContext,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { AddAssetBaseComponent } from '../add-asset-base.component';
import { AddDwellingCardComponent } from '../../edit-dwelling-card/edit-dwelling-card.component';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-asset-add-dwelling',
  templateUrl: './asset-add-dwelling.component.html',
  providers: [
    {
      provide: ClassName,
      useValue: 'AssetAddDwellingComponent',
    },
    SpaceComponentBaseParams,
  ],
  imports: [
    AddDwellingCardComponent,
    IonCard,
    SelectFromListComponent,
    FormsModule,
    IonButton,
  ],
})
export class AssetAddDwellingComponent
  extends AddAssetBaseComponent
  implements OnChanges
{
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  public readonly dwellingAsset = model<IAssetDwellingContext>();

  protected dwellingType?: AssetRealEstateType;
  protected readonly dwellingTypes: ISelectItem[] = [
    { id: 'house', title: 'House', iconName: 'home-outline' },
    { id: 'apartment', title: 'Apartment', iconName: 'business-outline' },
    { id: 'room', title: 'Room', iconName: 'storefront-outline' },
  ];

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['space'] && this.space && !this.dwellingAsset()) {
      this.dwellingAsset.set(this.newDwellingAsset());
    }
  }

  // Build a fresh draft dwelling asset. `space` comes from the base component
  // (SpaceComponentBaseParams), not necessarily as an @Input, so this must not
  // depend on an @Input `space` change having fired.
  private newDwellingAsset(): IAssetDwellingContext {
    return {
      id: '',
      space: this.space ?? { id: '' },
      dbo: {
        status: 'draft',
        category: 'dwelling',
        extraType: 'dwelling',
        extra: {
          rent_price: { value: 0, currency: 'USD' },
        },
        type: this.dwellingType,
        title: 'My dwelling',
        possession: 'owning',
        createdAt: new Date().toISOString() as unknown as timestamp,
        createdBy: '-',
        updatedAt: new Date().toISOString() as unknown as timestamp,
        updatedBy: '-',
      },
    } as unknown as IAssetDwellingContext;
  }

  // Called when the user picks the dwelling type. Creates the draft asset if it
  // doesn't exist yet (the new-asset wizard renders this component without a
  // bound [space], so ngOnChanges' space-change path never fires) and applies
  // the chosen type.
  protected onDwellingTypeChanged(): void {
    const base = this.dwellingAsset() ?? this.newDwellingAsset();
    this.dwellingAsset.set({
      ...base,
      space: this.space ?? base.space,
      dbo: {
        ...base.dbo,
        type: this.dwellingType,
      } as unknown as IAssetDwellingContext['dbo'],
    });
  }

  protected onAssetChanged(asset?: IAssetContext): void {
    if (!asset) {
      return;
    }
    this.dwellingAsset.set(asset as IAssetDwellingContext);
  }

  protected submitDwellingForm(): void {
    if (!this.space) {
      throw new Error('no team context');
    }
    const dwellingAsset = this.dwellingAsset();
    if (!dwellingAsset) {
      throw new Error('no dwellingType');
    }
    const assetDto = dwellingAsset?.dbo;
    if (!assetDto) {
      throw new Error('no asset');
    }
    this.isSubmitting = true;

    if (assetDto.extra) {
      if (assetDto.extra.numberOfBedrooms) {
        assetDto.extra.numberOfBedrooms = +assetDto.extra?.numberOfBedrooms;
      }
      if (assetDto.extra.areaSqM) {
        assetDto.extra.areaSqM = +assetDto.extra?.areaSqM;
      }
    }

    const request: {
      asset: IAssetDboBase<'dwelling', IAssetDwellingExtra & IAssetExtra>;
      spaceID: string;
    } = {
      asset: {
        ...assetDto,
        status: 'active',
        category: 'dwelling',
      } as unknown as IAssetDboBase<'dwelling', IAssetDwellingExtra & IAssetExtra>,
      spaceID: this.space?.id,
    };

    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
