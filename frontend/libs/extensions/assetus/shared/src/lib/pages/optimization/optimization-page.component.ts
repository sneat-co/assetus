import { Component, inject, Signal } from '@angular/core';
import { toObservable, toSignal } from '@angular/core/rxjs-interop';
import {
  IonBackButton,
  IonBadge,
  IonButtons,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardTitle,
  IonContent,
  IonHeader,
  IonItem,
  IonLabel,
  IonList,
  IonNote,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { ASSET_SERVICE, IRenewalItem } from '@sneat/extension-assetus-contract';
import { of } from 'rxjs';
import { map, switchMap } from 'rxjs/operators';
import { SpaceServiceModule } from '@sneat/space-services';

// Renewals page — the user-facing end of the renewal loop. Surfaces every
// upcoming renewal/expiry across all asset types (insurance, warranty, NCT/tax,
// utility, passport/licence, …) via the live AssetService.getRenewals read.
@Component({
  selector: 'assetus-optimization-page',
  templateUrl: './optimization-page.component.html',
  providers: [
    { provide: ClassName, useValue: 'OptimizationPageComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [
    SpaceServiceModule,
    IonHeader,
    IonToolbar,
    IonButtons,
    IonBackButton,
    IonTitle,
    IonContent,
    IonCard,
    IonCardHeader,
    IonCardTitle,
    IonCardContent,
    IonList,
    IonItem,
    IonLabel,
    IonNote,
    IonBadge,
  ],
})
export class OptimizationPageComponent extends SpaceBaseComponent {
  private readonly assetService = inject(ASSET_SERVICE);

  // Renewals due within ~13 months (covers a full annual cycle), soonest first,
  // kept live as the space's assets change.
  protected readonly $renewals: Signal<IRenewalItem[]> = toSignal(
    toObservable(this.$spaceRef).pipe(
      switchMap((space) =>
        space?.id
          ? this.assetService
              .getRenewals(space.id, 400)
              .pipe(map((r) => r.renewals))
          : of<IRenewalItem[]>([]),
      ),
    ),
    { initialValue: [] },
  );

  protected label(r: IRenewalItem): string {
    return r.assetName || r.kind;
  }

  // True once the due date is in the past (already overdue).
  protected isOverdue(r: IRenewalItem): boolean {
    return r.dueOn !== '' && r.dueOn < this.today();
  }

  private today(): string {
    return new Date().toISOString().slice(0, 10);
  }
}
