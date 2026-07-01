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
  AssetApplianceType,
  IAssetApplianceExtra,
  IAssetDboBase,
  IAssetExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { format, parseISO } from 'date-fns';
import { AddAssetBaseComponent } from '../add-asset-base.component';

type ApplianceDate = 'installedOn' | 'warrantyExpiresOn' | 'nextServiceDue';

// Create an "appliance" asset (category: 'appliances', extraType: 'appliance').
// The service/warranty dates feed maintenance + the Renewals page.
@Component({
  selector: 'assetus-asset-add-appliance',
  templateUrl: './asset-add-appliance.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddApplianceComponent' },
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
export class AssetAddApplianceComponent extends AddAssetBaseComponent {
  protected applianceType?: AssetApplianceType;
  protected readonly applianceTypes: ISelectItem[] = [
    { id: 'boiler', title: 'Boiler', iconName: 'flame-outline' },
    { id: 'washing_machine', title: 'Washing machine', iconName: 'water-outline' },
    { id: 'dishwasher', title: 'Dishwasher', iconName: 'restaurant-outline' },
    { id: 'fridge', title: 'Fridge', iconName: 'snow-outline' },
    { id: 'oven', title: 'Oven / cooker', iconName: 'flame-outline' },
    { id: 'hvac', title: 'Heating / AC', iconName: 'thermometer-outline' },
    { id: 'dryer', title: 'Dryer', iconName: 'shirt-outline' },
    { id: 'other_appliance', title: 'Other appliance', iconName: 'cube-outline' },
  ];

  protected assetName = '';
  protected make = '';
  protected model = '';
  protected serialNumber = '';
  protected installedOn = '';
  protected warrantyExpiresOn = '';
  protected nextServiceDue = '';

  protected get applianceTypeTitle(): string {
    return (
      this.applianceTypes.find((t) => t.id === this.applianceType)?.title ??
      'appliance'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.applianceType &&
      !!this.space &&
      !!(this.assetName.trim() || this.make.trim() || this.model.trim())
    );
  }

  protected formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMM yyyy')
      : '';
  }

  protected onDatePicked(
    field: ApplianceDate,
    value?: string | string[] | null,
  ): void {
    const iso = value && !Array.isArray(value) ? value.slice(0, 10) : '';
    if (field === 'installedOn') this.installedOn = iso;
    else if (field === 'warrantyExpiresOn') this.warrantyExpiresOn = iso;
    else this.nextServiceDue = iso;
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      [this.make, this.model].filter(Boolean).join(' ') ||
      this.applianceTypeTitle
    );
  }

  protected submitApplianceForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.applianceType) {
      throw new Error('no appliance type');
    }
    this.isSubmitting = true;
    const extra: IAssetApplianceExtra = {
      make: this.make.trim() || undefined,
      model: this.model.trim() || undefined,
      serialNumber: this.serialNumber.trim() || undefined,
      installedOn: this.installedOn || undefined,
      warrantyExpiresOn: this.warrantyExpiresOn || undefined,
      nextServiceDue: this.nextServiceDue || undefined,
    };
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'appliances',
        type: this.applianceType,
        possession: 'owning',
        extraType: 'appliance',
        extra,
      } as unknown as IAssetDboBase<'appliance', IAssetApplianceExtra & IAssetExtra>,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
