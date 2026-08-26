import { sneatAuthGuard } from '@sneat/auth-core';
import { appRoutes } from './app.routes';

describe('appRoutes', () => {
  it('redirects the root path to the vehicles home', () => {
    // `/` on the origin is the marketing landing; the app root redirects to the
    // app home at /vehicles (which itself resolves the active/family space).
    const root = appRoutes.find((r) => r.path === '');
    expect(root?.pathMatch).toBe('full');
    expect(root?.redirectTo).toBe('vehicles');
  });

  it('guards /vehicles so unauthenticated users go to login and resolves the space', () => {
    const vehicles = appRoutes.find((r) => r.path === 'vehicles');
    expect(typeof vehicles?.loadComponent).toBe('function');
    // sneatAuthGuard (login redirect) + the space-vehicles redirect guard.
    expect(vehicles?.canActivate?.length).toBe(2);
    expect(vehicles?.canActivate?.[0]).toBe(sneatAuthGuard);
  });

  it('mounts the space-scoped routes lazily', () => {
    const space = appRoutes.find(
      (r) => r.path === 'space/:spaceType/:spaceID',
    );
    expect(space).toBeDefined();
    expect(typeof space?.loadChildren).toBe('function');
  });
});
