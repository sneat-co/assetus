import { Component, OnChanges, SimpleChanges, input } from '@angular/core';
import { RouterModule } from '@angular/router';
import {
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardTitle,
  IonItem,
  IonLabel,
} from '@ionic/angular';
import { Period } from '@sneat/dto';
import { IAssetContext } from '@sneat/extension-assetus-contract';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-asset-card',
  templateUrl: './asset-card.component.html',
  imports: [
    RouterModule,
    IonCard,
    IonCardHeader,
    IonCardTitle,
    IonCardContent,
    IonItem,
    IonLabel,
  ],
})
export class AssetCardComponent implements OnChanges {
  readonly period = input<Period>();
  // TODO: Skipped for migration because:
  //  This input is used in a control flow expression (e.g. `@if` or `*ngIf`)
  //  and migrating would break narrowing currently.
  // TODO: Skipped for migration because:
  //  This input is used in a control flow expression (e.g. `@if` or `*ngIf`)
  //  and migrating would break narrowing currently.
  readonly asset = input.required<IAssetContext | undefined>();

  protected segment: 'expenses' | 'income' = 'expenses';

  ngOnChanges(changes: SimpleChanges): void {
    const asset = this.asset();
    if (changes['asset'] && asset) {
      // Default the segment from the live backend `financialDirection` field
      // (IAssetDbo). The legacy nested {incomes,expenses} totals shape this
      // previously inspected no longer exists on the live assetus backend
      // (totals is now IMoney[]).
      if (asset?.dbo?.financialDirection === 'income') {
        this.segment = 'income';
      }
    }
  }

  segmentChanged(ev: CustomEvent): void {
    this.segment = ev.detail.value;
  }
}
