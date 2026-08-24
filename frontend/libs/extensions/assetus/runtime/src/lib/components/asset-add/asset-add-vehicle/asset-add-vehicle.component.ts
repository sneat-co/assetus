import { Component, OnChanges, SimpleChanges, model } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { IonButton, IonCard } from '@ionic/angular';
import { ISelectItem, SelectFromListComponent } from '@sneat/ui';
import { timestamp } from '@sneat/dto';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import {
  AssetVehicleType,
  EngineTypes,
  FuelTypes,
  IAssetDboBase,
  IAssetExtra,
  IAssetVehicleExtra,
} from '@sneat/extension-assetus-contract';
import {
  IAssetContext,
  IAssetVehicleContext,
} from '@sneat/extension-assetus-contract';
import { format, parseISO } from 'date-fns';
import { AddAssetBaseComponent } from '../add-asset-base.component';
import { VehicleCardComponent } from '../../vehicle-card/vehicle-card.component';
import { ClassName } from '@sneat/ui';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
// Extends the published legacy AddAssetBaseComponent (its createAsset<Extra>
// flow differs from the MVP AssetService).
@Component({
  selector: 'assetus-asset-add-vehicle',
  templateUrl: './asset-add-vehicle.component.html',
  providers: [
    {
      provide: ClassName,
      useValue: 'AssetAddVehicleComponent',
    },
    SpaceComponentBaseParams,
  ],
  imports: [
    SelectFromListComponent,
    FormsModule,
    IonCard,
    VehicleCardComponent,
    IonButton,
  ],
})
export class AssetAddVehicleComponent
  extends AddAssetBaseComponent
  implements OnChanges
{
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  public readonly vehicleAsset = model<IAssetVehicleContext>();

  protected vehicleType?: AssetVehicleType;
  protected readonly vehicleTypes: ISelectItem[] = [
    { id: 'car', title: 'Car', iconName: 'car-outline' },
    { id: 'motorbike', title: 'Motorbike', iconName: 'bicycle-outline' },
    { id: 'boat', title: 'Boat', iconName: 'boat-outline' },
  ];

  protected countryIso2 = 'IE';
  protected regNumber = '';
  protected vin = '';
  protected yearOfBuild = '';
  protected engine = '';
  protected engines?: string[];

  protected nctExpires = ''; // ISO date string 'YYYY-MM-DD'
  protected taxExpires = ''; // ISO date string 'YYYY-MM-DD'
  protected nextServiceDue = ''; // ISO date string 'YYYY-MM-DD'

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['space'] && this.space && !this.vehicleAsset()) {
      this.vehicleAsset.set(this.newVehicleAsset());
    }
  }

  // Build a fresh draft vehicle asset. `space` is provided by the base component
  // (SpaceComponentBaseParams), not necessarily as an @Input, so this must not
  // depend on an @Input `space` change having fired.
  private newVehicleAsset(): IAssetVehicleContext {
    return {
      id: '',
      space: this.space ?? { id: '' },
      dbo: {
        status: 'draft',
        category: 'vehicles',
        extraType: 'vehicle',
        extra: {
          make: '',
          model: '',
          engineFuel: FuelTypes.unknown,
          engineType: EngineTypes.unknown,
        },
        type: this.vehicleType,
        possession: 'owning',
        createdAt: new Date().toISOString() as unknown as timestamp,
        createdBy: '-',
        updatedAt: new Date().toISOString() as unknown as timestamp,
        updatedBy: '-',
      },
    } as unknown as IAssetVehicleContext;
  }

  protected onAssetChanged(asset?: IAssetContext): void {
    if (!asset) {
      return;
    }
    this.vehicleAsset.set(asset as IAssetVehicleContext);
  }

  // Called when the user picks the vehicle type. Creates the draft asset if it
  // doesn't exist yet (the new-asset wizard renders this component without a
  // bound [space], so ngOnChanges' space-change path never fires) and applies
  // the chosen type with a fresh extra.
  onVehicleTypeChanged(): void {
    const base = this.vehicleAsset() ?? this.newVehicleAsset();
    this.vehicleAsset.set({
      ...base,
      space: this.space ?? base.space,
      dbo: {
        ...base.dbo,
        type: this.vehicleType,
        extraType: 'vehicle',
        extra: {
          make: '',
          model: '',
          regNumber: '',
          engineType: '',
          engineFuel: '',
        },
      } as unknown as IAssetVehicleContext['dbo'],
    });
  }

  formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMMM yyyy')
      : '';
  }

  protected submitVehicleForm(): void {
    if (!this.space) {
      throw 'no team context';
    }
    if (!this.vehicleType) {
      throw 'no vehicleType';
    }
    const assetDto = this.vehicleAsset()?.dbo;
    if (!assetDto) {
      throw new Error('no asset');
    }
    this.isSubmitting = true;
    // The backend requires a non-empty name, but the vehicle form collects
    // make/model/reg-number rather than a free-text name — derive one.
    const extra = assetDto.extra as IAssetVehicleExtra | undefined;
    const name =
      [extra?.make, extra?.model].filter(Boolean).join(' ').trim() ||
      extra?.regNumber ||
      this.vehicleTypes.find((t) => t.id === this.vehicleType)?.title ||
      'Vehicle';
    let request: {
      asset: IAssetDboBase<'vehicle', IAssetVehicleExtra & IAssetExtra>;
      spaceID: string;
    } = {
      asset: {
        ...assetDto,
        name,
        status: 'active',
        category: 'vehicles',
      } as unknown as IAssetDboBase<'vehicle', IAssetVehicleExtra & IAssetExtra>,
      spaceID: this.space?.id,
    };
    if (this.yearOfBuild) {
      request = {
        ...request,
        asset: { ...request.asset, yearOfBuild: +this.yearOfBuild },
      };
    }

    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
