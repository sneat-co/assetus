import { sneatAuthGuard } from '@sneat/auth-core';
import { appRoutes } from './app.routes';

describe('appRoutes', () => {
  it('redirects the root path to the boats home', () => {
    // `/` on the origin is the marketing landing; the app root redirects to the
    // app home at /boats (which itself resolves the active/family space).
    const root = appRoutes.find((r) => r.path === '');
    expect(root?.pathMatch).toBe('full');
    expect(root?.redirectTo).toBe('boats');
  });

  it('guards /boats so unauthenticated users go to login and resolves the space', () => {
    const boats = appRoutes.find((r) => r.path === 'boats');
    expect(typeof boats?.loadComponent).toBe('function');
    // sneatAuthGuard (login redirect) + the space-boats redirect guard.
    expect(boats?.canActivate?.length).toBe(2);
    expect(boats?.canActivate?.[0]).toBe(sneatAuthGuard);
  });

  it('mounts the space-scoped routes lazily', () => {
    const space = appRoutes.find(
      (r) => r.path === 'space/:spaceType/:spaceID',
    );
    expect(space).toBeDefined();
    expect(typeof space?.loadChildren).toBe('function');
  });
});
