import { appEnvironmentConfig } from '@sneat/app';
import { IEnvironmentConfig } from '@sneat/core';

// Single environment for assetus — fail-safe by construction. appEnvironmentConfig
// returns this production config on every deployed domain and the Firebase
// emulator config only on localhost (decided at runtime from the hostname). No
// environment.prod.ts / fileReplacements: a mis-built or mis-deployed bundle can
// never point real users at the emulator.
//
// Reuses the shared sneat production Firebase project (sneat-eur3-1) — assetus
// shares auth, spaces and Firestore with the rest of the sneat ecosystem.
export const assetusAppEnvironmentConfig: IEnvironmentConfig =
  appEnvironmentConfig({
    production: true,
    agents: {},
    firebaseConfig: {
      projectId: 'sneat-eur3-1',
      appId: '1:588648831063:web:303af7e0c5f8a7b10d6b12',
      apiKey: 'AIzaSyCeQu1WC182yD0VHrRm4nHUxVf27fY-MLQ',
      // Pin authDomain to the project's Firebase Hosting domain, which serves
      // the OAuth handler (/__/auth/handler) with correct continue-URLs. We do
      // NOT default it to the current origin: assetus.app is served by a
      // Cloudflare Worker, not Firebase Hosting, so it can't serve the handler
      // (a reverse-proxy of /__/ made the handler reachable but produced
      // auth/invalid-continue-uri). The signed-in session is still persisted
      // first-party on the app origin regardless of authDomain.
      authDomain: 'sneat-eur3-1.firebaseapp.com',
      messagingSenderId: '588648831063',
      measurementId: 'G-TYBDTV738R',
    },
    // Full-page redirect sign-in is the robust default for a freshly-deployed
    // domain. BaseAppComponent completes it via getRedirectResult().
    signInMethod: 'redirect',
  });
