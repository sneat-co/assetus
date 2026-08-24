import { Component, model } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { IonCard, IonItem, IonLabel } from '@ionic/angular';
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
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  public readonly asset = model<IAssetContext>();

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
    const asset = this.asset();
    if (asset?.dbo) {
      this.asset.set({
        ...asset,
        dbo: { ...asset.dbo, possession: possession as AssetPossession },
      });
    }
  }
}
