import { Route } from '@angular/router';
import {
  assetusRoutes,
  AssetusSpaceMenuComponent,
} from '@sneat/extension-assetus-shared';
import { contactusRoutes } from '@sneat/extension-contactus-internal';
import { calendariusRoutes } from '@sneat/extension-calendarius-internal';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, yachtius space shell. Provides SpaceComponentBaseParams to all children,
// mounts the new Boats cockpit at 'boats', then reuses the assetus routes
// (assets/asset/new-asset/…) plus the shared contacts + calendar pages.
export const yachtiusSpaceRoutes: Route[] = [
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
        redirectTo: 'boats',
      },
      {
        path: 'boats',
        data: { title: 'Boats' },
        loadComponent: () =>
          import('./boats/yachtius-boats-page.component').then(
            (m) => m.YachtiusBoatsPageComponent,
          ),
      },
      ...assetusRoutes,
      ...contactusRoutes,
      ...calendariusRoutes,
    ],
  },
];
