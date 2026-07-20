import { Route } from '@angular/router';
import { assetusSpaceRoutes } from '@sneat/extension-assetus';
import { calendariusRoutes } from '@sneat/extension-calendarius-internal';
import { contactusRoutes } from '@sneat/extension-contactus-internal';

const motoriusRoutes: Route[] = [
  {
    path: 'vehicles',
    data: { title: 'Vehicles' },
    loadComponent: () =>
      import('./vehicles/motorius-vehicles-page.component').then(
        (m) => m.MotoriusVehiclesPageComponent,
      ),
  },
];

export const motoriusSpaceRoutes = assetusSpaceRoutes(
  [...motoriusRoutes, ...contactusRoutes, ...calendariusRoutes],
  'vehicles',
);
