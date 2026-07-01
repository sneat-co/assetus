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
  AssetUtilityType,
  IAssetDboBase,
  IAssetExtra,
  IAssetUtilityExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { format, parseISO } from 'date-fns';
import { AddAssetBaseComponent } from '../add-asset-base.component';

// Create a "utility" account/contract (category: 'utility', extraType:
// 'utility'). The renewalDate drives the (annual) renewal + ReQuoter switch.
@Component({
  selector: 'assetus-asset-add-utility',
  templateUrl: './asset-add-utility.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddUtilityComponent' },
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
export class AssetAddUtilityComponent extends AddAssetBaseComponent {
  protected utilityType?: AssetUtilityType;
  protected readonly utilityTypes: ISelectItem[] = [
    { id: 'electricity', title: 'Electricity', iconName: 'flash-outline' },
    { id: 'gas', title: 'Gas', iconName: 'flame-outline' },
    { id: 'water', title: 'Water', iconName: 'water-outline' },
    { id: 'broadband', title: 'Broadband', iconName: 'wifi-outline' },
    { id: 'mobile', title: 'Mobile', iconName: 'phone-portrait-outline' },
    { id: 'tv', title: 'TV', iconName: 'tv-outline' },
    { id: 'streaming', title: 'Streaming', iconName: 'play-circle-outline' },
    { id: 'other_utility', title: 'Other', iconName: 'receipt-outline' },
  ];

  protected assetName = '';
  protected provider = '';
  protected accountNumber = '';
  protected tariff = '';
  protected renewalDate = '';
  protected contractEndsOn = '';

  protected get utilityTypeTitle(): string {
    return (
      this.utilityTypes.find((t) => t.id === this.utilityType)?.title ??
      'utility'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.utilityType &&
      !!this.space &&
      !!(this.assetName.trim() || this.provider.trim())
    );
  }

  protected formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMM yyyy')
      : '';
  }

  protected onDatePicked(
    field: 'renewalDate' | 'contractEndsOn',
    value?: string | string[] | null,
  ): void {
    const iso = value && !Array.isArray(value) ? value.slice(0, 10) : '';
    if (field === 'renewalDate') this.renewalDate = iso;
    else this.contractEndsOn = iso;
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      [this.provider, this.utilityTypeTitle].filter(Boolean).join(' ') ||
      this.utilityTypeTitle
    );
  }

  protected submitUtilityForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.utilityType) {
      throw new Error('no utility type');
    }
    this.isSubmitting = true;
    const extra: IAssetUtilityExtra = {
      provider: this.provider.trim() || undefined,
      accountNumber: this.accountNumber.trim() || undefined,
      tariff: this.tariff.trim() || undefined,
      renewalDate: this.renewalDate || undefined,
      contractEndsOn: this.contractEndsOn || undefined,
    };
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'utility',
        type: this.utilityType,
        possession: 'owning',
        extraType: 'utility',
        extra,
      } as unknown as IAssetDboBase<'utility', IAssetUtilityExtra & IAssetExtra>,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
