import {
  Component,
  Input,
  OnChanges,
  SimpleChanges,
  ViewChild,
  input,
  model,
} from '@angular/core';
import { FormControl, FormsModule, ReactiveFormsModule } from '@angular/forms';
import {
  IonCard,
  IonItemDivider,
  IonLabel,
  IonList,
} from '@ionic/angular';
import { carMakes } from '@sneat/extension-assetus-contract';
import { IAssetContext, IAssetVehicleContext } from '@sneat/extension-assetus-contract';
import { IAssetVehicleExtra } from '@sneat/extension-assetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import { CountryInputComponent } from '@sneat/components';
import { AssetPossessionCardComponent } from '../asset-possession-card/asset-possession-card.component';
import { AssetRegNumberInputComponent } from '../asset-reg-number-input/asset-reg-number-input.component';
import { MakeModelCardComponent } from '../make-model-card/make-model-card.component';
import { VehicleEngineComponent } from '../vehicle-engine/vehicle-engine.component';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-vehicle-card',
  templateUrl: './vehicle-card.component.html',
  imports: [
    FormsModule,
    ReactiveFormsModule,
    CountryInputComponent,
    MakeModelCardComponent,
    AssetPossessionCardComponent,
    VehicleEngineComponent,
    AssetRegNumberInputComponent,
    IonCard,
    IonList,
    IonItemDivider,
    IonLabel,
  ],
})
export class VehicleCardComponent implements OnChanges {
  readonly space = input.required<ISpaceContext | undefined>();

  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  readonly vehicleAsset = model.required<IAssetVehicleContext | undefined>();

  protected readonly regNumber = new FormControl<string>('');

  makeVal?: string;
  modelVal?: string | undefined;

  makes?: string[];
  models: string[] | undefined;
  engine = '';
  yearBuildNumber?: number;
  yearBuildVal?: string;

  // TODO: Skipped for migration because:
  //  Accessor inputs cannot be migrated as they are too complex.
  // TODO: Skipped for migration because:
  //  Accessor inputs cannot be migrated as they are too complex.
  @Input() set make(v: string) {
    this.makeVal = v;
    this.makes = Object.keys(carMakes);
    this.populateModels();
  }

  // TODO: Skipped for migration because:
  //  Accessor inputs cannot be migrated as they are too complex.
  // TODO: Skipped for migration because:
  //  Accessor inputs cannot be migrated as they are too complex.
  @Input() set model(v: string) {
    this.modelVal = v;
  }

  // TODO: Skipped for migration because:
  //  Accessor inputs cannot be migrated as they are too complex.
  // TODO: Skipped for migration because:
  //  Accessor inputs cannot be migrated as they are too complex.
  @Input() set yearBuild(v: number) {
    this.yearBuildNumber = v;
    this.yearBuildVal = v.toString();
  }

  @ViewChild(AssetRegNumberInputComponent, { static: false })
  regNumberInputComponent?: AssetRegNumberInputComponent;

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['vehicleAsset']) {
      if (!this.regNumber.dirty) {
        const extra = this.vehicleAsset()?.dbo?.extra as
          | IAssetVehicleExtra
          | undefined;
        this.regNumber.setValue(extra?.regNumber || '');
      }
    }
  }

  countryChanged(value: string): void {
    const vehicleAsset = this.vehicleAsset();
    if (vehicleAsset?.dbo) {
      this.vehicleAsset.set({
        ...vehicleAsset,
        dbo: { ...vehicleAsset.dbo, countryID: value },
      });
      setTimeout(
        () => this.regNumberInputComponent?.focusToRegNumberInput(),
        100,
      );
    }
  }

  protected regNumberSkipped = false;

  protected onRegNumberSkipped(): void {
    this.regNumberSkipped = true;
  }

  protected onRegNumberChanged(value: string): void {
    this.regNumber.setValue(value);
    const vehicleAsset = this.vehicleAsset();
    if (vehicleAsset?.dbo) {
      const extra = {
        ...(vehicleAsset.dbo.extra as IAssetVehicleExtra),
        regNumber: value,
      };
      this.vehicleAsset.set({
        ...vehicleAsset,
        dbo: {
          ...vehicleAsset.dbo,
          extra,
        },
      });
    }
  }

  makeChanged(make?: string): void {
    const value = make ?? '';
    this.makeVal = value;
    const vehicleAsset = this.vehicleAsset();
    if (vehicleAsset?.dbo) {
      this.vehicleAsset.set({
        ...vehicleAsset,
        dbo: {
          ...vehicleAsset.dbo,
          extra: {
            ...(vehicleAsset.dbo.extra as IAssetVehicleExtra),
            make: value,
          },
        },
      });
    }
    this.populateModels();
  }

  protected onAssetChanged(asset?: IAssetContext): void {
    if (!asset) {
      return;
    }
    this.vehicleAsset.set(asset as IAssetVehicleContext);
  }

  protected modelChanged(model?: string): void {
    const value = model ?? '';
    const vehicleAsset = this.vehicleAsset();
    if (vehicleAsset?.dbo) {
      this.vehicleAsset.set({
        ...vehicleAsset,
        dbo: {
          ...vehicleAsset.dbo,
          extra: {
            ...(vehicleAsset.dbo.extra as IAssetVehicleExtra),
            model: value,
          },
        },
      });
    }
  }

  private populateModels(): void {
    if (!this.makeVal) {
      this.models = undefined;
      this.modelVal = undefined;
      return;
    }
    const make = carMakes[this.makeVal];
    this.models = make.models.map((v) => v.id);
    if (this.modelVal && this.models.indexOf(this.modelVal) <= 0) {
      this.modelVal = undefined;
    }
  }
}
