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
import {
  ASSET_SERVICE,
  IExpiringDocument,
} from '@sneat/extension-assetus-contract';
import { of } from 'rxjs';
import { map, switchMap } from 'rxjs/operators';

// Savings / renewals page. Surfaces the real documents (licence, insurance, …)
// that are expiring soon — the renewal-reminder / ReQuoter re-quote prompt —
// using the live AssetService.listExpiringDocuments read.
@Component({
  selector: 'assetus-optimization-page',
  templateUrl: './optimization-page.component.html',
  providers: [
    { provide: ClassName, useValue: 'OptimizationPageComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [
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

  // Documents expiring within ~4 months, soonest first, kept live as the space
  // (and its assets) change.
  protected readonly $expiring: Signal<IExpiringDocument[]> = toSignal(
    toObservable(this.$spaceRef).pipe(
      switchMap((space) =>
        space?.id
          ? this.assetService
              .listExpiringDocuments(space.id, 120)
              .pipe(map((r) => r.documents))
          : of<IExpiringDocument[]>([]),
      ),
    ),
    { initialValue: [] },
  );

  protected docLabel(doc: IExpiringDocument): string {
    return doc.asset?.name || doc.docType || 'Document';
  }

  // True once the validity date is in the past (already expired).
  protected isExpired(doc: IExpiringDocument): boolean {
    return doc.expiresOn !== '' && doc.expiresOn < this.today();
  }

  private today(): string {
    return new Date().toISOString().slice(0, 10);
  }
}
