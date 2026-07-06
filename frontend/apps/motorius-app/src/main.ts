// Main entry point for motorius.app
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter } from '@angular/router';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import { SneatApp } from '@sneat/core';
import { authRoutes } from '@sneat/auth-ui';
import { provideAssetusInternal } from '@sneat/extension-assetus-internal';
import { provideContactusInternal } from '@sneat/extension-contactus-internal';
import { provideCalendariusInternal } from '@sneat/extension-calendarius-internal';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { motoriusAppEnvironmentConfig } from './environments/environment';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, {
  providers: [
    ...getStandardSneatProviders(motoriusAppEnvironmentConfig),
    // Bind assetus contract tokens (ASSET_SERVICE) to their concrete impls.
    ...provideAssetusInternal(),
    // Reused Contacts + Calendar pages need their contract tokens wired too.
    ...provideContactusInternal(),
    ...provideCalendariusInternal(),
    // 'motorius' is not yet a member of @sneat/core's SneatApp union; cast
    // until registered upstream (tracked follow-up).
    provideAppInfo({ appId: 'motorius' as SneatApp, appTitle: 'Motorius.app' }),
    provideRouter([...appRoutes, ...authRoutes]),
    provideRolesByType(undefined),
  ],
}).catch((err) => console.error(err));

registerIonicons();
