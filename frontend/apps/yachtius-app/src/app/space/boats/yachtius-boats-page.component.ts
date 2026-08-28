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

export interface IBoatRow {
  id: string;
  dbo: IAssetDbo;
}

// Pure filter for the household boats list — exported so it is unit-tested
// without a TestBed. Keeps only vehicles whose subtype is 'boat'.
export function filterBoatRows(rows: readonly IBoatRow[]): IBoatRow[] {
  return rows.filter((r) => r.dbo.category === 'vehicles' && r.dbo.type === 'boat');
}

// The Yachtius cockpit: the space's boats (assetus assets, category=vehicles,
// type=boat) plus a "What's due" renewals panel from assetService.getRenewals().
// Reuses the assetus ASSET_SERVICE + routes for every drill-in; owns no data of
// its own.
@Component({
  selector: 'yachtius-boats-page',
  templateUrl: './yachtius-boats-page.component.html',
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
    { provide: ClassName, useValue: 'YachtiusBoatsPageComponent' },
    SpaceComponentBaseParams,
  ],
})
export class YachtiusBoatsPageComponent extends SpaceBaseComponent {
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);

  protected readonly $boats = signal<IBoatRow[]>([]);
  protected readonly $renewals = signal<IRenewalItem[]>([]);

  private boatsSub?: Subscription;
  private renewalsSub?: Subscription;

  constructor() {
    super();
    this.spaceIDChanged$
      .pipe(takeUntil(this.destroyed$))
      .subscribe((spaceID) => {
        this.watchBoats(spaceID);
        this.loadRenewals(spaceID);
      });
  }

  private watchBoats(spaceID?: string): void {
    this.boatsSub?.unsubscribe();
    if (!spaceID) {
      this.$boats.set([]);
      return;
    }
    this.boatsSub = this.assetService
      .watchAssets(spaceID)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (rows) => this.$boats.set(filterBoatRows(rows)),
        error: this.errorLogger.logErrorHandler('Failed to watch boats'),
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

  protected goBoat(row: IBoatRow): void {
    this.navigateForwardToSpacePage(`asset/${row.id}`, {
      state: { asset: row.dbo, space: this.space },
    }).catch(this.errorLogger.logErrorHandler('Failed to open boat'));
  }

  protected goRenewal(item: IRenewalItem): void {
    this.navigateForwardToSpacePage(`asset/${item.assetID}`).catch(
      this.errorLogger.logErrorHandler('Failed to open asset'),
    );
  }

  protected newBoat(): void {
    this.navigateForwardToSpacePage('new-asset').catch(
      this.errorLogger.logErrorHandler('Failed to open new boat page'),
    );
  }
}
