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
  IonLabel,
  IonPopover,
  IonSelect,
  IonSelectOption,
  IonToggle,
} from '@ionic/angular/standalone';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import {
  AssetDigitalAssetType,
  CurrencyList,
  CurrencyCode,
  IAssetDboBase,
  IAssetDigitalAssetExtra,
  IAssetExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { format, parseISO } from 'date-fns';
import { AddAssetBaseComponent } from '../add-asset-base.component';

// Create a "digital asset" (category: 'digital_asset', extraType:
// 'digital_asset') — a domain name, software licence or digital collectible.
// renewalDate drives renewals & the ReQuoter switch prompt, same as utility.
@Component({
  selector: 'assetus-asset-add-digital-asset',
  templateUrl: './asset-add-digital-asset.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddDigitalAssetComponent' },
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
    IonToggle,
    IonLabel,
  ],
})
export class AssetAddDigitalAssetComponent extends AddAssetBaseComponent {
  protected digitalAssetType?: AssetDigitalAssetType;
  protected readonly digitalAssetTypes: ISelectItem[] = [
    { id: 'domain', title: 'Domain name', iconName: 'globe-outline' },
    { id: 'software_license', title: 'Software licence', iconName: 'key-outline' },
    { id: 'digital_collectible', title: 'Digital collectible', iconName: 'shapes-outline' },
    { id: 'other_digital', title: 'Other', iconName: 'cloud-outline' },
  ];

  protected readonly currencies: CurrencyCode[] = CurrencyList;

  protected assetName = '';
  protected registrar = '';
  protected identifier = '';
  protected renewalDate = '';
  protected autoRenew = false;
  protected renewalCost?: number;
  protected renewalCurrency: CurrencyCode = 'USD';

  protected get digitalAssetTypeTitle(): string {
    return (
      this.digitalAssetTypes.find((t) => t.id === this.digitalAssetType)
        ?.title ?? 'digital asset'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.digitalAssetType &&
      !!this.space &&
      !!(this.assetName.trim() || this.identifier.trim())
    );
  }

  protected formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMM yyyy')
      : '';
  }

  protected onRenewalDatePicked(value?: string | string[] | null): void {
    this.renewalDate = value && !Array.isArray(value) ? value.slice(0, 10) : '';
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      this.identifier.trim() ||
      this.digitalAssetTypeTitle
    );
  }

  protected submitDigitalAssetForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.digitalAssetType) {
      throw new Error('no digital asset type');
    }
    this.isSubmitting = true;
    const extra: IAssetDigitalAssetExtra = {
      registrar: this.registrar.trim() || undefined,
      identifier: this.identifier.trim() || undefined,
      renewalDate: this.renewalDate || undefined,
      autoRenew: this.autoRenew || undefined,
      renewalCost: this.renewalCost
        ? { value: this.renewalCost, currency: this.renewalCurrency }
        : undefined,
    };
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'digital_asset',
        type: this.digitalAssetType,
        possession: 'owning',
        extraType: 'digital_asset',
        extra,
      } as unknown as IAssetDboBase<
        'digital_asset',
        IAssetDigitalAssetExtra & IAssetExtra
      >,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
