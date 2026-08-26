import { ApplicationConfig, provideZonelessChangeDetection } from '@angular/core';
import { provideRouter } from '@angular/router';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import { authRoutes } from '@sneat/auth-ui';
import { provideAssetus } from '@sneat/extension-assetus';
import { provideContactus } from '@sneat/extension-contactus';
import { provideCalendarius } from '@sneat/extension-calendarius';
import { appRoutes } from './app.routes';
import { yachtiusAppEnvironmentConfig } from '../environments/environment';

export const appConfig: ApplicationConfig = {
  providers: [
    provideZonelessChangeDetection(),
    ...getStandardSneatProviders(yachtiusAppEnvironmentConfig),
    ...provideAssetus(),
    ...provideContactus(),
    ...provideCalendarius(),
    provideAppInfo({ appId: 'yachtius', appTitle: 'Yachtius.app' }),
    provideRouter([...appRoutes, ...authRoutes]),
    provideRolesByType(undefined),
  ],
};
