import { Route } from '@angular/router';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { assetusRoutes } from './assetus-routing';
import { AssetusSpaceMenuComponent } from './space-menu/assetus-space-menu.component';

/** Builds the Assetus shell while applications compose their extra routes. */
export function assetusSpaceRoutes(
  additionalRoutes: Route[] = [],
  defaultRoute = 'assets',
): Route[] {
  return [
    {
      path: '',
      providers: [SpaceComponentBaseParams],
      children: [
        { path: '', component: AssetusSpaceMenuComponent, outlet: 'menu' },
        { path: '', pathMatch: 'full', redirectTo: defaultRoute },
        ...assetusRoutes,
        ...additionalRoutes,
      ],
    },
  ];
}
