import { Route } from '@angular/router';
import { assetusSpaceRoutes } from '@sneat/extension-assetus';
import { calendariusRoutes } from '@sneat/extension-calendarius-internal';
import { contactusRoutes } from '@sneat/extension-contactus-internal';

const yachtiusRoutes: Route[] = [
  {
    path: 'boats',
    data: { title: 'Boats' },
    loadComponent: () =>
      import('./boats/yachtius-boats-page.component').then(
        (m) => m.YachtiusBoatsPageComponent,
      ),
  },
];

export const yachtiusSpaceRoutes = assetusSpaceRoutes(
  [...yachtiusRoutes, ...contactusRoutes, ...calendariusRoutes],
  'boats',
);
