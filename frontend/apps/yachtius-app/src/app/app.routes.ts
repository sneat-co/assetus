import { Route } from '@angular/router';
import { sneatAuthGuard } from '@sneat/auth-core';
import { spaceHomeRedirectGuard } from '@sneat/space-services';

export const appRoutes: Route[] = [
  {
    // '/' is served by the marketing landing; the app home lives at a real path.
    path: '',
    pathMatch: 'full',
    redirectTo: 'boats',
  },
  {
    // App "home". Signed-in users are redirected to their active space's
    // boats cockpit by spaceHomeRedirectGuard('boats'); the spaces-list
    // here renders only as a fallback for users with no space yet.
    path: 'boats',
    loadComponent: () =>
      import('./home/yachtius-home-page.component').then(
        (m) => m.YachtiusHomePageComponent,
      ),
    canActivate: [sneatAuthGuard, spaceHomeRedirectGuard('boats')],
    data: { title: 'My boats' },
  },
  {
    path: 'space/:spaceType/:spaceID',
    loadChildren: () =>
      import('./space/yachtius-space.routes').then((m) => m.yachtiusSpaceRoutes),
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
