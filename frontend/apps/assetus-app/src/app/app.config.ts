import { ApplicationConfig, provideZonelessChangeDetection } from '@angular/core';
import { provideRouter } from '@angular/router';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import { SneatApp } from '@sneat/core';
import { authRoutes } from '@sneat/auth-ui';
import { provideAssetus } from '@sneat/extension-assetus';
import { provideContactus } from '@sneat/extension-contactus';
import { provideCalendariusInternal } from '@sneat/extension-calendarius-internal';
import { appRoutes } from './app.routes';
import { assetusAppEnvironmentConfig } from '../environments/environment';

export const appConfig: ApplicationConfig = {
  providers: [
    provideZonelessChangeDetection(),
    ...getStandardSneatProviders(assetusAppEnvironmentConfig),
    ...provideAssetus(),
    ...provideContactus(),
    ...provideCalendariusInternal(),
    // 'assetus' is not yet a member of the @sneat/core SneatApp union; cast
    // until it is registered upstream (tracked follow-up).
    provideAppInfo({ appId: 'assetus' as SneatApp, appTitle: 'Assetus.app' }),
    provideRouter([...appRoutes, ...authRoutes]),
    provideRolesByType(undefined),
  ],
};
