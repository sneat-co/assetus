import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { IonCard, IonItem, IonLabel } from '@ionic/angular/standalone';
import { ISelectItem, SelectFromListComponent } from '@sneat/ui';
import { AssetPossession, AssetPossessions } from '@sneat/extension-assetus-contract';
import { IAssetContext } from '@sneat/extension-assetus-contract';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-asset-possession-card',
  templateUrl: './asset-possession-card.component.html',
  imports: [FormsModule, SelectFromListComponent, IonCard, IonItem, IonLabel],
})
export class AssetPossessionCardComponent {
  @Input() public asset?: IAssetContext;
  @Output() public readonly assetChange = new EventEmitter<IAssetContext>();

  // No iconName: select-from-list renders the item's iconName as a start-icon
  // on the selected value too, so a 'radio-button-off' here shows up as a stray
  // radio circle next to the chosen possession.
  protected readonly possessionOptions: ISelectItem[] = AssetPossessions.map(
    (p) => ({
      id: p,
      title: p,
    }),
  );

  protected onPossessionChanged(possession: string): void {
    if (this.asset?.dbo) {
      this.asset = {
        ...this.asset,
        dbo: { ...this.asset.dbo, possession: possession as AssetPossession },
      };
      this.assetChange.emit(this.asset);
    }
  }
}
