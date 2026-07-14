// Main entry point for yachtius.app
import { bootstrapApplication } from '@angular/platform-browser';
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
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { yachtiusAppEnvironmentConfig } from './environments/environment';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, {
  providers: [
    ...getStandardSneatProviders(yachtiusAppEnvironmentConfig),
    ...provideAssetus(),
    ...provideContactus(),
    ...provideCalendarius(),
    provideAppInfo({ appId: 'yachtius', appTitle: 'Yachtius.app' }),
    provideRouter([...appRoutes, ...authRoutes]),
    provideRolesByType(undefined),
  ],
}).catch((err) => console.error(err));

registerIonicons();
