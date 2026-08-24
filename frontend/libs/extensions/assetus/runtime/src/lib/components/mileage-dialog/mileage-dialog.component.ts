import { Component, inject, input } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule } from '@angular/forms';
import {
  ModalController,
  IonButton,
  IonButtons,
  IonContent,
  IonInput,
  IonItem,
  IonList,
  IonSelect,
  IonSelectOption,
  IonTitle,
  IonToolbar,
} from '@ionic/angular';
import { IIdAndBrief } from '@sneat/core';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import {
  ASSET_SERVICE,
  IAssetDbo,
  IAssetService,
  CurrencyList,
  CurrencyCode,
  FuelVolumeUnitTypes,
  FuelVolumeUnit,
  MileageUnit,
  MileageUnitTypes,
  ICreateVehicleRecordRequest,
} from '@sneat/extension-assetus-contract';
import { ISpaceBrief } from '@sneat/dto';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-mileage-dialog',
  templateUrl: './mileage-dialog.component.html',
  styleUrls: ['./mileage-dialog.component.scss'],
  imports: [
    IonTitle,
    IonContent,
    IonList,
    IonItem,
    IonInput,
    IonSelect,
    ReactiveFormsModule,
    IonSelectOption,
    IonToolbar,
    IonButtons,
    IonButton,
  ],
})
export class MileAgeDialogComponent {
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);
  private readonly modalCtrl = inject(ModalController);

  readonly space = input<IIdAndBrief<ISpaceBrief>>();
  // TODO: Skipped for migration because:
  //  This input is used in a control flow expression (e.g. `@if` or `*ngIf`)
  //  and migrating would break narrowing currently.
  // TODO: Skipped for migration because:
  //  This input is used in a control flow expression (e.g. `@if` or `*ngIf`)
  //  and migrating would break narrowing currently.
  readonly asset = input<IIdAndBrief<IAssetDbo>>();

  protected currencyList: CurrencyCode[] = CurrencyList;
  protected fuelVolumeUnitTypes = FuelVolumeUnitTypes;
  protected mileageUnitTypes = MileageUnitTypes;

  protected fuelVolume = new FormControl<number | undefined>(undefined);
  protected fuelVolumeUnit = new FormControl<FuelVolumeUnit | undefined>(
    undefined,
  );

  protected fuelCost = new FormControl<number | undefined>(undefined);
  protected currency = new FormControl<CurrencyCode | undefined>(undefined);

  protected mileage = new FormControl<number | undefined>(undefined);
  protected mileageUnit = new FormControl<MileageUnit | undefined>(undefined);

  protected addVehicleRecordForm = new FormGroup({
    fuelVolume: this.fuelVolume,
    fuelVolumeUnit: this.fuelVolumeUnit,

    fuelCost: this.fuelCost,
    currency: this.currency,

    mileage: this.mileage,
    mileageUnit: this.mileageUnit,
  });

  submit(): void {
    const asset = this.asset();
    if (!asset?.id) {
      throw new Error('assetId is not set');
    }
    const space = this.space();
    if (!space?.id) {
      throw new Error('spaceId is not set');
    }

    if (
      (this.fuelVolume.value !== undefined) !==
      (this.fuelVolumeUnit.value !== undefined)
    ) {
      throw new Error(
        'fuelVolume and fuelVolumeUnit should be both set or both unset',
      );
    }

    if (
      (this.fuelCost.value !== undefined) !==
      (this.currency.value !== undefined)
    ) {
      throw new Error('fuelCost and currency should be both set or both unset');
    }

    if (
      (this.mileage.value !== undefined) !==
      (this.mileageUnit.value !== undefined)
    ) {
      throw new Error(
        'mileage and mileageUnit should be both set or both unset',
      );
    }

    const request: ICreateVehicleRecordRequest = {
      spaceID: space.id,
      assetID: asset.id,
      fuelVolume: this.fuelVolume.value || undefined,
      fuelVolumeUnit: this.fuelVolumeUnit.value || undefined,
      fuelCost: this.fuelCost.value || undefined,
      currency: this.currency.value || undefined,
      mileage: this.mileage.value || undefined,
      mileageUnit: this.mileageUnit.value || undefined,
    };

    this.assetService.addVehicleRecord(request).subscribe({
      next: (_id) => {
        this.modalCtrl
          .dismiss()
          .catch(
            this.errorLogger.logErrorHandler(
              'Failed to dismiss modal on success',
            ),
          );
      },
      error: (err) => {
        console.error('Failed to add vehicle record:', err);
      },
    });
  }

  cancel(): void {
    this.modalCtrl
      .dismiss()
      .catch(
        this.errorLogger.logErrorHandler('Failed to dismiss modal on cancel'),
      );
  }
}
