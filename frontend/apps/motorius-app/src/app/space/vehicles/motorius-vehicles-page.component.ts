import { Component, inject, signal } from '@angular/core';
import { IonBadge } from '@ionic/angular/ion-badge';
import { IonButton } from '@ionic/angular/ion-button';
import { IonButtons } from '@ionic/angular/ion-buttons';
import { IonContent } from '@ionic/angular/ion-content';
import { IonHeader } from '@ionic/angular/ion-header';
import { IonIcon } from '@ionic/angular/ion-icon';
import { IonItem } from '@ionic/angular/ion-item';
import { IonLabel } from '@ionic/angular/ion-label';
import { IonList } from '@ionic/angular/ion-list';
import { IonListHeader } from '@ionic/angular/ion-list-header';
import { IonMenuButton } from '@ionic/angular/ion-menu-button';
import { IonNote } from '@ionic/angular/ion-note';
import { IonTitle } from '@ionic/angular/ion-title';
import { IonToolbar } from '@ionic/angular/ion-toolbar';
import { SpaceServiceModule } from '@sneat/space-services';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { Subscription } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import {
  ASSET_SERVICE,
  IAssetDbo,
  IAssetService,
  IRenewalItem,
} from '@sneat/extension-assetus-contract';

export interface IVehicleRow {
  id: string;
  dbo: IAssetDbo;
}

// Pure filter for the household vehicle list — exported so it is unit-tested
// without a TestBed. Keeps only assets whose category is 'vehicles'.
export function filterVehicleRows(
  rows: readonly IVehicleRow[],
): IVehicleRow[] {
  return rows.filter((r) => r.dbo.category === 'vehicles');
}

// The Motorius cockpit: the space's vehicles (assetus assets, category=vehicles)
// plus a "What's due" renewals panel from assetService.getRenewals(). Reuses the
// assetus ASSET_SERVICE + routes for every drill-in; owns no data of its own.
@Component({
  selector: 'motorius-vehicles-page',
  templateUrl: './motorius-vehicles-page.component.html',
  imports: [
    SpaceServiceModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonMenuButton,
    IonButton,
    IonIcon,
    IonContent,
    IonList,
    IonListHeader,
    IonItem,
    IonLabel,
    IonNote,
    IonBadge,
  ],
  providers: [
    { provide: ClassName, useValue: 'MotoriusVehiclesPageComponent' },
    SpaceComponentBaseParams,
  ],
})
export class MotoriusVehiclesPageComponent extends SpaceBaseComponent {
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);

  protected readonly $vehicles = signal<IVehicleRow[]>([]);
  protected readonly $renewals = signal<IRenewalItem[]>([]);

  private vehiclesSub?: Subscription;
  private renewalsSub?: Subscription;

  constructor() {
    super();
    this.spaceIDChanged$
      .pipe(takeUntil(this.destroyed$))
      .subscribe((spaceID) => {
        this.watchVehicles(spaceID);
        this.loadRenewals(spaceID);
      });
  }

  private watchVehicles(spaceID?: string): void {
    this.vehiclesSub?.unsubscribe();
    if (!spaceID) {
      this.$vehicles.set([]);
      return;
    }
    this.vehiclesSub = this.assetService
      .watchAssets(spaceID)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (rows) => this.$vehicles.set(filterVehicleRows(rows)),
        error: this.errorLogger.logErrorHandler('Failed to watch vehicles'),
      });
  }

  private loadRenewals(spaceID?: string): void {
    this.renewalsSub?.unsubscribe();
    if (!spaceID) {
      this.$renewals.set([]);
      return;
    }
    this.renewalsSub = this.assetService
      .getRenewals(spaceID, 90)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (resp) => this.$renewals.set(resp.renewals),
        error: this.errorLogger.logErrorHandler('Failed to load renewals'),
      });
  }

  protected goVehicle(row: IVehicleRow): void {
    this.navigateForwardToSpacePage(`asset/${row.id}`, {
      state: { asset: row.dbo, space: this.space },
    }).catch(this.errorLogger.logErrorHandler('Failed to open vehicle'));
  }

  protected goRenewal(item: IRenewalItem): void {
    this.navigateForwardToSpacePage(`asset/${item.assetID}`).catch(
      this.errorLogger.logErrorHandler('Failed to open asset'),
    );
  }

  protected newVehicle(): void {
    this.navigateForwardToSpacePage('new-asset').catch(
      this.errorLogger.logErrorHandler('Failed to open new vehicle page'),
    );
  }
}
