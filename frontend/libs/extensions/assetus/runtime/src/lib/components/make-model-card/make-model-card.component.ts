import {
  Component,
  ViewChild,
  input,
  model,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { IonInput, IonItem } from '@ionic/angular';
import { SelectFromListComponent } from '@sneat/ui';
import { AssetType } from '@sneat/extension-assetus-contract';
import { carMakes, IMake, IModel } from '@sneat/extension-assetus-contract';

// Ported from legacy ext-assetus-components (legacy assetus components lib).
@Component({
  selector: 'assetus-make-model-card',
  templateUrl: './make-model-card.component.html',
  imports: [SelectFromListComponent, FormsModule, IonItem, IonInput],
})
export class MakeModelCardComponent {
  readonly assetType = input<AssetType>();
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  readonly make = model<string>();
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  // TODO: Skipped for migration because:
  //  Your application code writes to the input. This prevents migration.
  readonly model = model<string>();

  @ViewChild('modelSelector', { static: false })
  modelSelector?: SelectFromListComponent;

  public makes: IMake[] = Object.keys(carMakes).map((id) => ({
    id,
    title: id,
  }));
  public models: IModel[] = [
    { id: 'A4', title: 'A4' },
    { id: 'A6', title: 'A6' },
  ];

  protected isKnownMake(): boolean {
    const make = this.make();
    return !!make && !!carMakes[make];
  }

  protected isKnownModel(): boolean {
    const model = this.model()?.toLowerCase();
    return (
      !!model &&
      !!this.models?.length &&
      this.models.some((m) => m.id == model || m.title.toLowerCase() === model)
    );
  }

  protected onMakeChanged(makeValue?: string): void {
    this.make.set(makeValue);
    const make = makeValue ? carMakes[makeValue] : undefined;
    if (make) {
      this.models = make.models.map((v) => ({ id: v.id, title: v.id }));
    } else {
      this.models = [];
    }
    if (this.model()) {
      this.model.set('');
    }
    this.modelSelector?.focus();
  }

  protected onModelChanged(model?: string): void {
    this.model.set(model);
  }
}
