import { Route } from '@angular/router';
import { sneatAuthGuard } from '@sneat/auth-core';
import { spaceHomeRedirectGuard } from '@sneat/space-services';

export const appRoutes: Route[] = [
  {
    // '/' is served by the marketing landing; the app home lives at a real path.
    path: '',
    pathMatch: 'full',
    redirectTo: 'vehicles',
  },
  {
    // App "home". Signed-in users are redirected to their active space's
    // vehicles cockpit by spaceHomeRedirectGuard('vehicles'); the spaces-list
    // here renders only as a fallback for users with no space yet.
    path: 'vehicles',
    loadComponent: () =>
      import('./home/motorius-home-page.component').then(
        (m) => m.MotoriusHomePageComponent,
      ),
    canActivate: [sneatAuthGuard, spaceHomeRedirectGuard('vehicles')],
    data: { title: 'My vehicles' },
  },
  {
    path: 'space/:spaceType/:spaceID',
    loadChildren: () =>
      import('./space/motorius-space.routes').then((m) => m.motoriusSpaceRoutes),
  },
  {
    path: 'signed-out',
    pathMatch: 'full',
    redirectTo: 'login',
  },
  {
    path: 'my',
    loadComponent: () =>
      import('./my/my-profile-page.component').then(
        (m) => m.MyProfilePageComponent,
      ),
    canActivate: [sneatAuthGuard],
    data: { title: 'My profile' },
  },
];
