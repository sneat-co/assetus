import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonButton,
  IonCard,
  IonInput,
  IonItem,
} from '@ionic/angular/standalone';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import {
  AssetExtraType,
  IAssetDboBase,
  IAssetExtra,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { AddAssetBaseComponent } from '../add-asset-base.component';

// Create a "game" asset (category: 'games') — board games, card games, video
// games, RPGs, puzzles and other games tracked in a club or household inventory.
// The games category carries no dedicated extraType in the current contract, so
// the form submits category:'games' with no extra block.
@Component({
  selector: 'assetus-asset-add-game',
  templateUrl: './asset-add-game.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddGameComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [IonCard, SelectFromListComponent, FormsModule, IonItem, IonInput, IonButton],
})
export class AssetAddGameComponent extends AddAssetBaseComponent {
  protected gameKind?: string;
  protected readonly gameKinds: ISelectItem[] = [
    { id: 'board_game', title: 'Board game', iconName: 'grid-outline' },
    { id: 'card_game', title: 'Card game', iconName: 'albums-outline' },
    { id: 'video_game', title: 'Video game', iconName: 'game-controller-outline' },
    { id: 'rpg', title: 'RPG / tabletop RPG', iconName: 'dice-outline' },
    { id: 'puzzle', title: 'Puzzle', iconName: 'extension-puzzle-outline' },
    { id: 'other_game', title: 'Other', iconName: 'shapes-outline' },
  ];

  protected assetName = '';
  protected publisher = '';

  protected get gameKindTitle(): string {
    return (
      this.gameKinds.find((k) => k.id === this.gameKind)?.title ?? 'game'
    );
  }

  protected get canSubmit(): boolean {
    return (
      !!this.gameKind &&
      !!this.space &&
      !!(this.assetName.trim() || this.publisher.trim())
    );
  }

  protected defaultName(): string {
    return (
      this.assetName.trim() ||
      [this.publisher].filter(Boolean).join(' ') ||
      this.gameKindTitle
    );
  }

  protected submitGameForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.gameKind) {
      throw new Error('no game kind selected');
    }
    this.isSubmitting = true;
    const request = {
      asset: {
        title: this.defaultName(),
        status: 'active',
        category: 'games',
        type: this.gameKind,
        possession: 'owning',
      } as unknown as IAssetDboBase<AssetExtraType, IAssetExtra>,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
