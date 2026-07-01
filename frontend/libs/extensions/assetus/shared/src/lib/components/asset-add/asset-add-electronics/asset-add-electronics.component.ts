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
} from '@ionic/angular/standalone';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import {
  AssetElectronicsType,
  IAssetDboBase,
  IAssetElectronicsExtra,
  IAssetExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { format, parseISO } from 'date-fns';
import { AddAssetBaseComponent } from '../add-asset-base.component';

// Create an "electronics" asset (category: 'electronics', extraType:
// 'electronics'). serial/imei matter for insurance & theft; warrantyExpiresOn
// feeds the Renewals page.
@Component({
  selector: 'assetus-asset-add-electronics',
  templateUrl: './asset-add-electronics.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddElectronicsComponent' },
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
  ],
})
export class AssetAddElectronicsComponent extends AddAssetBaseComponent {
  protected electronicsType?: AssetElectronicsType;
  protected readonly electronicsTypes: ISelectItem[] = [
    { id: 'laptop', title: 'Laptop', iconName: 'laptop-outline' },
    { id: 'phone', title: 'Phone', iconName: 'phone-portrait-outline' },
    { id: 'tablet', title: 'Tablet', iconName: 'tablet-portrait-outline' },
    { id: 'camera', title: 'Camera', iconName: 'camera-outline' },
    { id: 'tv', title: 'TV', iconName: 'tv-outline' },
    { id: 'console', title: 'Games console', iconName: 'game-controller-outline' },
    { id: 'audio', title: 'Audio', iconName: 'headset-outline' },
    { id: 'wearable', title: 'Wearable', iconName: 'watch-outline' },
    { id: 'other_electronics', title: 'Other', iconName: 'hardware-chip-outline' },
  ];

  protected assetName = '';
  protected make = '';
  protected model = '';
  protected serialNumber = '';
  protected imei = '';
  protected storageCapacity = '';
  protected warrantyExpiresOn = '';

  protected get electronicsTypeTitle(): string {
    return (
      this.electronicsTypes.find((t) => t.id === this.electronicsType)?.title ??
      'device'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.electronicsType &&
      !!this.space &&
      !!(this.assetName.trim() || this.make.trim() || this.model.trim())
    );
  }

  protected formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMM yyyy')
      : '';
  }

  protected onWarrantyPicked(value?: string | string[] | null): void {
    this.warrantyExpiresOn =
      value && !Array.isArray(value) ? value.slice(0, 10) : '';
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      [this.make, this.model].filter(Boolean).join(' ') ||
      this.electronicsTypeTitle
    );
  }

  protected submitElectronicsForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.electronicsType) {
      throw new Error('no electronics type');
    }
    this.isSubmitting = true;
    const extra: IAssetElectronicsExtra = {
      make: this.make.trim() || undefined,
      model: this.model.trim() || undefined,
      serialNumber: this.serialNumber.trim() || undefined,
      imei: this.imei.trim() || undefined,
      storageCapacity: this.storageCapacity.trim() || undefined,
      warrantyExpiresOn: this.warrantyExpiresOn || undefined,
    };
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'electronics',
        type: this.electronicsType,
        possession: 'owning',
        extraType: 'electronics',
        extra,
      } as unknown as IAssetDboBase<'electronics', IAssetElectronicsExtra & IAssetExtra>,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
