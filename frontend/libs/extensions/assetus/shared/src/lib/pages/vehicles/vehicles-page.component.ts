import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonBackButton,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonIcon,
  IonInput,
  IonItem,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { AssetsListComponent } from '../../components';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { SpaceServiceModule } from '@sneat/space-services';

// Category-specific vehicle list. The generic `assets` route remains the
// complete inventory; this route preserves the richer vehicle rows/actions
// (registration, build year and mileage recording) from AssetsListComponent.
@Component({
  selector: 'assetus-vehicles-page',
  templateUrl: './vehicles-page.component.html',
  providers: [
    { provide: ClassName, useValue: 'VehiclesPageComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [
    FormsModule,
    SpaceServiceModule,
    IonToolbar,
    IonButtons,
    IonHeader,
    IonBackButton,
    IonTitle,
    IonButton,
    IonIcon,
    IonContent,
    IonItem,
    IonInput,
    AssetsListComponent,
  ],
})
export class VehiclesPageComponent extends SpaceBaseComponent {
  protected filter = '';

  protected clearFilter(): void {
    this.filter = '';
  }

  protected goNew(): void {
    this.navigateForwardToSpacePage('new-asset/vehicles').catch(
      this.errorLogger.logErrorHandler(
        'Failed to navigate to new vehicle page',
      ),
    );
  }
}
