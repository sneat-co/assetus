import { sneatAuthGuard } from '@sneat/auth-core';
import { appRoutes } from './app.routes';

describe('appRoutes', () => {
  it('redirects the root path to the assets home', () => {
    // `/` on the origin is the marketing landing; the app root redirects to the
    // app home at /assets (which itself resolves the active/family space).
    const root = appRoutes.find((r) => r.path === '');
    expect(root?.pathMatch).toBe('full');
    expect(root?.redirectTo).toBe('assets');
  });

  it('guards /assets so unauthenticated users go to login and resolves the space', () => {
    const assets = appRoutes.find((r) => r.path === 'assets');
    expect(typeof assets?.loadComponent).toBe('function');
    // sneatAuthGuard (login redirect) + the space-assets redirect guard.
    expect(assets?.canActivate?.length).toBe(2);
    expect(assets?.canActivate?.[0]).toBe(sneatAuthGuard);
  });

  it('mounts the space-scoped routes lazily', () => {
    const space = appRoutes.find(
      (r) => r.path === 'space/:spaceType/:spaceID',
    );
    expect(space).toBeDefined();
    expect(typeof space?.loadChildren).toBe('function');
  });
});
