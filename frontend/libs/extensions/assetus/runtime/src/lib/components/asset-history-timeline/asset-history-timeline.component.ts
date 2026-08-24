import {
  ChangeDetectionStrategy,
  Component,
  OnChanges,
  inject,
  signal,
  input
} from '@angular/core';
import {
  IonIcon,
  IonItem,
  IonLabel,
  IonList,
  IonListHeader,
  IonNote,
  IonText,
} from '@ionic/angular';
import { ErrorLogger, IErrorLogger } from '@sneat/core';
import {
  ASSET_SERVICE,
  IAssetService,
  IHistoryEvent,
} from '@sneat/extension-assetus-contract';

// Append-only asset history timeline (Task 11). Renders every recorded event,
// including the Transferred entry with its prior and new owner.
@Component({
  selector: 'assetus-asset-history-timeline',
  templateUrl: './asset-history-timeline.component.html',
  imports: [
    IonList,
    IonListHeader,
    IonItem,
    IonLabel,
    IonNote,
    IonIcon,
    IonText,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AssetHistoryTimelineComponent implements OnChanges {
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);
  private readonly errorLogger = inject<IErrorLogger>(ErrorLogger);

  readonly spaceID = input<string>();
  readonly assetID = input<string>();

  protected readonly $events = signal<IHistoryEvent[]>([]);

  ngOnChanges(): void {
    const spaceID = this.spaceID();
    const assetID = this.assetID();
    if (!spaceID || !assetID) {
      this.$events.set([]);
      return;
    }
    this.assetService.getHistory(spaceID, assetID).subscribe({
      next: (res) => this.$events.set(res.events ?? []),
      error: this.errorLogger.logErrorHandler('Failed to load asset history'),
    });
  }

  protected iconFor(type: IHistoryEvent['type']): string {
    switch (type) {
      case 'purchased':
        return 'cart';
      case 'repaired':
        return 'build';
      case 'transferred':
        return 'swap-horizontal';
      case 'sold':
        return 'cash';
      case 'donated':
        return 'gift';
      case 'lost':
        return 'help-circle';
      default:
        return 'ellipse';
    }
  }
}
