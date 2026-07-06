import { Route } from '@angular/router';
import {
  assetusRoutes,
  AssetusSpaceMenuComponent,
} from '@sneat/extension-assetus-shared';
import { contactusRoutes } from '@sneat/extension-contactus-internal';
import { calendariusRoutes } from '@sneat/extension-calendarius-internal';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, motorius space shell. Provides SpaceComponentBaseParams to all children,
// mounts the new Vehicles cockpit at 'vehicles', then reuses the assetus routes
// (assets/asset/new-asset/…) plus the shared contacts + calendar pages.
export const motoriusSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        path: '',
        component: AssetusSpaceMenuComponent,
        outlet: 'menu',
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'vehicles',
      },
      {
        path: 'vehicles',
        data: { title: 'Vehicles' },
        loadComponent: () =>
          import('./vehicles/motorius-vehicles-page.component').then(
            (m) => m.MotoriusVehiclesPageComponent,
          ),
      },
      ...assetusRoutes,
      ...contactusRoutes,
      ...calendariusRoutes,
    ],
  },
];
