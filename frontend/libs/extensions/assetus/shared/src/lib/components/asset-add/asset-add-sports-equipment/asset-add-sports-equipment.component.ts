import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonButton,
  IonCard,
  IonInput,
  IonItem,
} from '@ionic/angular/standalone';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import {
  AssetSportsEquipmentType,
  BicycleKind,
  bicycleKinds,
  IAssetDboBase,
  IAssetExtra,
  IAssetSportsEquipmentExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { AddAssetBaseComponent } from '../add-asset-base.component';

// Create a "sports equipment" asset (category: 'sports_equipment', extraType:
// 'sports_equipment') — bicycles primarily, but the make/model/frame-number
// shape fits any sports gear item. bicycleKind only applies to 'bicycle'.
@Component({
  selector: 'assetus-asset-add-sports-equipment',
  templateUrl: './asset-add-sports-equipment.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddSportsEquipmentComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [IonCard, SelectFromListComponent, FormsModule, IonItem, IonInput, IonButton],
})
export class AssetAddSportsEquipmentComponent extends AddAssetBaseComponent {
  protected sportsEquipmentType?: AssetSportsEquipmentType;
  protected readonly sportsEquipmentTypes: ISelectItem[] = [
    { id: 'bicycle', title: 'Bicycle', iconName: 'bicycle-outline' },
    { id: 'kite', title: 'Kite', iconName: 'triangle-outline' },
    { id: 'surf_board', title: 'Surf board', iconName: 'water-outline' },
    { id: 'wing', title: 'Wing', iconName: 'airplane-outline' },
    { id: 'wetsuit', title: 'Wetsuit', iconName: 'body-outline' },
  ];

  protected readonly bicycleKindOptions: ISelectItem[] = bicycleKinds.map(
    (id) => ({ id, title: this.titleizeBicycleKind(id) }),
  );

  protected assetName = '';
  protected make = '';
  protected model = '';
  protected frameNumber = '';
  protected bicycleKind?: BicycleKind;

  protected get isBicycle(): boolean {
    return this.sportsEquipmentType === 'bicycle';
  }

  protected get sportsEquipmentTypeTitle(): string {
    return (
      this.sportsEquipmentTypes.find((t) => t.id === this.sportsEquipmentType)
        ?.title ?? 'sports equipment'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.sportsEquipmentType &&
      !!this.space &&
      !!(this.assetName.trim() || this.make.trim() || this.model.trim())
    );
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      [this.make, this.model].filter(Boolean).join(' ') ||
      this.sportsEquipmentTypeTitle
    );
  }

  private titleizeBicycleKind(kind: BicycleKind): string {
    return kind
      .split('_')
      .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
      .join(' ');
  }

  protected submitSportsEquipmentForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.sportsEquipmentType) {
      throw new Error('no sports equipment type');
    }
    this.isSubmitting = true;
    const extra: IAssetSportsEquipmentExtra = {
      make: this.make.trim() || undefined,
      model: this.model.trim() || undefined,
      frameNumber: this.frameNumber.trim() || undefined,
      bicycleKind: this.isBicycle ? this.bicycleKind : undefined,
    };
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'sports_equipment',
        type: this.sportsEquipmentType,
        possession: 'owning',
        extraType: 'sports_equipment',
        extra,
      } as unknown as IAssetDboBase<
        'sports_equipment',
        IAssetSportsEquipmentExtra & IAssetExtra
      >,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
