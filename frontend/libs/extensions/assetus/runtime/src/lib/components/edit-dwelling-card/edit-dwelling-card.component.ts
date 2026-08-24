import {
  Component,
  OnChanges,
  SimpleChanges,
  input,
  model,
} from '@angular/core';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';
import { IonCard, IonInput, IonItem, IonList } from '@ionic/angular';
import { CountrySelectorComponent } from '@sneat/components';
import { IAssetContext, IAssetDwellingContext } from '@sneat/extension-assetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import { AssetPossessionCardComponent } from '../asset-possession-card/asset-possession-card.component';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-edit-dwelling-card',
  templateUrl: './edit-dwelling-card.component.html',
  imports: [
    FormsModule,
    ReactiveFormsModule,
    CountrySelectorComponent,
    AssetPossessionCardComponent,
    IonCard,
    IonList,
    IonItem,
    IonInput,
  ],
})
export class AddDwellingCardComponent implements OnChanges {
  readonly space = input.required<ISpaceContext | undefined>();

  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  readonly dwellingAsset = model.required<IAssetDwellingContext | undefined>();

  protected title = '';
  protected address = '';
  protected rent_price_amount?: number;
  protected rent_price_currency = 'USD';
  protected number_of_bedrooms?: number;
  protected areaSqM?: number;

  ngOnChanges(changes: SimpleChanges): void {
    const spaceChanges = changes['space'];
    const space = this.space();
    const dwellingAsset = this.dwellingAsset();
    if (
      spaceChanges &&
      space?.dbo?.countryID &&
      dwellingAsset?.dbo &&
      !dwellingAsset.dbo.countryID
    ) {
      this.dwellingAsset.set({
        ...dwellingAsset,
        dbo: { ...dwellingAsset.dbo, countryID: space.dbo.countryID },
      });
    }

    if (changes['dwellingAsset']) {
      this.title = dwellingAsset?.dbo?.name || '';
      this.address = dwellingAsset?.dbo?.extra?.address?.lines || '';
      this.rent_price_amount =
        dwellingAsset?.dbo?.extra?.rent_price?.value;
      this.rent_price_currency =
        dwellingAsset?.dbo?.extra?.rent_price?.currency || 'USD';
      this.number_of_bedrooms =
        dwellingAsset?.dbo?.extra?.numberOfBedrooms;
      this.areaSqM = dwellingAsset?.dbo?.extra?.areaSqM;
    }
  }

  protected onBriefFieldChanged(field: string, value: string): void {
    const dwellingAsset = this.dwellingAsset();
    if (dwellingAsset?.dbo) {
      this.dwellingAsset.set({
        ...dwellingAsset,
        dbo: {
          ...dwellingAsset.dbo,
          [field]: value,
        },
      });
    }
  }

  protected onExtraFieldChanged(field: string, value: string): void {
    const dwellingAsset = this.dwellingAsset();
    if (dwellingAsset?.dbo && dwellingAsset?.dbo?.extra) {
      this.dwellingAsset.set({
        ...dwellingAsset,
        dbo: {
          ...dwellingAsset.dbo,
          extra: {
            ...dwellingAsset.dbo.extra,
            [field]: value,
          },
        },
      });
    }
  }

  protected onRentPriceFieldChanged(field: string, value: string): void {
    const dwellingAsset = this.dwellingAsset();
    if (dwellingAsset?.dbo?.extra?.rent_price) {
      this.dwellingAsset.set({
        ...dwellingAsset,
        dbo: {
          ...dwellingAsset.dbo,
          extra: {
            ...dwellingAsset.dbo.extra,
            rent_price: {
              ...dwellingAsset.dbo.extra.rent_price,
              [field]: value,
            },
          },
        },
      });
    }
  }

  protected onCountryChanged(value: string): void {
    const dwellingAsset = this.dwellingAsset();
    if (dwellingAsset?.dbo) {
      this.dwellingAsset.set({
        ...dwellingAsset,
        dbo: { ...dwellingAsset.dbo, countryID: value },
      });
    }
  }

  protected onAssetChanged(asset?: IAssetContext): void {
    if (!asset) {
      return;
    }
    this.dwellingAsset.set(asset as IAssetDwellingContext);
  }
}
