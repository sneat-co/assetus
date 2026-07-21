import { Route } from '@angular/router';
import { AuthGuard } from '@angular/fire/auth-guard';
import { redirectToLoginIfNotSignedIn } from '@sneat/auth-core';
import { spaceHomeRedirectGuard } from '@sneat/space-services';

export const appRoutes: Route[] = [
  {
    // The app is mounted at the site root, but `/` itself is served by the
    // marketing landing (see landings/worker.js). So the app's home lives at a
    // real path — `/assets` — giving it a stable, reloadable URL. `''` (reached
    // e.g. by @sneat/auth-ui's post-login navigateRoot('/')) redirects there
    // client-side, so signed-in users land on /assets and refreshing stays in
    // the app instead of falling back to the landing.
    path: '',
    pathMatch: 'full',
    redirectTo: 'assets',
  },
  {
    // The app "home". Unauthenticated visitors -> /login (AuthGuard). Signed-in
    // visitors are redirected to their active space's assets (or their family
    // space's assets) by the shared spaceHomeRedirectGuard('assets'); the
    // spaces-list component
    // here only renders as a fallback for users with no space yet.
    path: 'assets',
    loadComponent: () =>
      import('./home/assetus-home-page.component').then(
        (m) => m.AssetusHomePageComponent,
      ),
    canActivate: [AuthGuard, spaceHomeRedirectGuard('assets')],
    data: {
      title: 'My assets',
      authGuardPipe: () => redirectToLoginIfNotSignedIn,
    },
  },
  {
    // Space-scoped routes host the assetus pages, mirroring sneat-app's
    // space/:spaceType/:spaceID mount point.
    path: 'space/:spaceType/:spaceID',
    loadChildren: () =>
      import('./space/assetus-space.routes').then(
        (m) => m.assetusAppSpaceRoutes,
      ),
  },
  {
    // sneat-auth-menu-item navigates here on sign-out; mirror sneat-app and
    // redirect to the login page (where the sign-in form is shown).
    path: 'signed-out',
    pathMatch: 'full',
    redirectTo: 'login',
  },
  {
    // User profile (linked auth accounts, country). Linked from the side menu's
    // sneat-auth-menu-item "signed in as" row. Guarded like the home page.
    path: 'my',
    loadComponent: () =>
      import('./my/my-profile-page.component').then(
        (m) => m.MyProfilePageComponent,
      ),
    canActivate: [AuthGuard],
    data: { title: 'My profile', authGuardPipe: () => redirectToLoginIfNotSignedIn },
  },
];
