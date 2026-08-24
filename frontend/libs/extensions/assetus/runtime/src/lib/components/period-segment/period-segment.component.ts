import { Component, EventEmitter, Output, model } from '@angular/core';
import {
  IonLabel,
  IonSegment,
  IonSegmentButton,
} from '@ionic/angular';
import { Period } from '@sneat/dto';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-period-segment',
  templateUrl: './period-segment.component.html',
  imports: [IonSegment, IonSegmentButton, IonLabel],
})
export class PeriodSegmentComponent {
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  public readonly period = model<Period>();

  @Output() changed = new EventEmitter<Period>();

  segmentChanged(ev: CustomEvent): void {
    this.period.set(ev.detail.value);
    this.changed.emit(this.period());
  }
}
