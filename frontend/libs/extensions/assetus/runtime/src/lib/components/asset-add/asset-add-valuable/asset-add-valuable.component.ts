import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonButton,
  IonButtons,
  IonCard,
  IonDatetime,
  IonIcon,
  IonInput,
  IonItem,
  IonPopover,
  IonSelect,
  IonSelectOption,
} from '@ionic/angular/standalone';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import {
  AssetValuableType,
  CurrencyList,
  CurrencyCode,
  IAssetDboBase,
  IAssetExtra,
  IAssetValuableExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { format, parseISO } from 'date-fns';
import { AddAssetBaseComponent } from '../add-asset-base.component';

// Create a "valuable" asset (category: 'valuables', extraType: 'valuable') —
// jewelry, watches, art, collectibles. material + appraisedValue/appraisalDate
// are the fields that make a valuable insurable/sellable.
@Component({
  selector: 'assetus-asset-add-valuable',
  templateUrl: './asset-add-valuable.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddValuableComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [
    IonCard,
    SelectFromListComponent,
    FormsModule,
    IonItem,
    IonInput,
    IonButton,
    IonButtons,
    IonIcon,
    IonPopover,
    IonDatetime,
    IonSelect,
    IonSelectOption,
  ],
})
export class AssetAddValuableComponent extends AddAssetBaseComponent {
  protected valuableType?: AssetValuableType;
  protected readonly valuableTypes: ISelectItem[] = [
    { id: 'jewelry', title: 'Jewelry', iconName: 'diamond-outline' },
    { id: 'watch', title: 'Watch', iconName: 'watch-outline' },
    { id: 'art', title: 'Art', iconName: 'color-palette-outline' },
    { id: 'collectible', title: 'Collectible', iconName: 'ribbon-outline' },
    { id: 'antique', title: 'Antique', iconName: 'time-outline' },
    { id: 'other_valuable', title: 'Other', iconName: 'sparkles-outline' },
  ];

  protected readonly currencies: CurrencyCode[] = CurrencyList;

  protected assetName = '';
  protected material = '';
  protected appraisedValue?: number;
  protected appraisedCurrency: CurrencyCode = 'USD';
  protected appraisalDate = '';
  protected certificateNumber = '';

  protected get valuableTypeTitle(): string {
    return (
      this.valuableTypes.find((t) => t.id === this.valuableType)?.title ??
      'valuable'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.valuableType &&
      !!this.space &&
      !!(this.assetName.trim() || this.material.trim())
    );
  }

  protected formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMM yyyy')
      : '';
  }

  protected onAppraisalDatePicked(value?: string | string[] | null): void {
    this.appraisalDate = value && !Array.isArray(value) ? value.slice(0, 10) : '';
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      this.material.trim() ||
      this.valuableTypeTitle
    );
  }

  protected submitValuableForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.valuableType) {
      throw new Error('no valuable type');
    }
    this.isSubmitting = true;
    const extra: IAssetValuableExtra = {
      material: this.material.trim() || undefined,
      appraisedValue: this.appraisedValue
        ? { value: this.appraisedValue, currency: this.appraisedCurrency }
        : undefined,
      appraisalDate: this.appraisalDate || undefined,
      certificateNumber: this.certificateNumber.trim() || undefined,
    };
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'valuables',
        type: this.valuableType,
        possession: 'owning',
        extraType: 'valuable',
        extra,
      } as unknown as IAssetDboBase<'valuable', IAssetValuableExtra & IAssetExtra>,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
