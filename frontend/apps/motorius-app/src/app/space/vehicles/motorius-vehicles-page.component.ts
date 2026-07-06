import { Component } from '@angular/core';
import { IonContent, IonHeader, IonTitle, IonToolbar } from '@ionic/angular/standalone';

@Component({
  selector: 'motorius-vehicles-page',
  template: `<ion-header><ion-toolbar><ion-title>Vehicles</ion-title></ion-toolbar></ion-header><ion-content></ion-content>`,
  imports: [IonHeader, IonToolbar, IonTitle, IonContent],
})
export class MotoriusVehiclesPageComponent {}
