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
export const yachtiusAppEnvironmentConfig: IEnvironmentConfig =
  appEnvironmentConfig({
    production: true,
    agents: {},
    firebaseConfig: {
      projectId: 'sneat-eur3-1',
      appId: '1:588648831063:web:303af7e0c5f8a7b10d6b12',
      apiKey: 'AIzaSyCeQu1WC182yD0VHrRm4nHUxVf27fY-MLQ',
      // Pin authDomain to sneat.app — the ecosystem's shared Firebase Hosting
      // custom domain on this project. It serves the FULL OAuth reserved
      // namespace (/__/auth/handler AND /__/firebase/init.json). We do NOT use
      // the current origin (assetus.app is a Cloudflare Worker, not Firebase
      // Hosting, so it can't serve the handler), and we do NOT use the default
      // <project>.firebaseapp.com domain: it serves /__/auth/handler but 404s
      // on /__/firebase/init.json, which the SDK's handler fetches to finalize
      // sign-in — breaking the Google redirect flow. sneat.app is a Firebase
      // Hosting custom domain so it's auto-authorized for auth; the signed-in
      // session is still persisted first-party on the app origin (assetus.app).
      authDomain: 'sneat.app',
      messagingSenderId: '588648831063',
      measurementId: 'G-TYBDTV738R',
    },
    // Popup sign-in — REQUIRED because authDomain (sneat.app) differs from the
    // app origin (assetus.app). signInWithRedirect finalizes the credential on
    // the authDomain and relies on reading it back across origins on return;
    // browsers now block that third-party storage, so getRedirectResult() came
    // back empty and the user bounced to sneat.app/ then back to /login still
    // signed out. Popup returns the credential to the opener via postMessage —
    // no cross-origin storage, session persists first-party on assetus.app.
    signInMethod: 'popup',
    // GA4 for yachtius — reports to yachtius' own per-domain property/stream
    // (shared with the yachtius.com marketing landing; every hit tagged
    // surface=app). Sent via gtag through the shared analytics fan-out (see
    // provideSneatAnalytics, auto-wired by getStandardSneatProviders).
    googleAnalytics: { measurementId: 'G-TD04G2ERRS' },
  });
