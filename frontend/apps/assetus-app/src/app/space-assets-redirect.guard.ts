import { inject } from '@angular/core';
import { CanActivateFn, Router, UrlTree } from '@angular/router';
import { currentSpacePath, SpaceTypeFamily } from '@sneat/core';
import { SneatUserService } from '@sneat/auth-core';
import { filter, firstValueFrom } from 'rxjs';

// Guards the `/assets` route: instead of showing a spaces list, send the user
// straight to their assets.
//
//   1. If a space is already active (remembered in local storage) -> that
//      space's assets: /space/{type}/{id}/assets.
//   2. Otherwise wait for the signed-in user's record and redirect to their
//      FAMILY space's assets: /space/family/{id}/assets.
//   3. If the user has no family space (e.g. brand-new, no spaces yet) -> allow
//      the `/assets` route to render its fallback (the spaces list, where they
//      can create/pick a space).
//
// Runs AFTER AuthGuard, so the user is already authenticated here.
export const spaceAssetsRedirectGuard: CanActivateFn = async (): Promise<
  boolean | UrlTree
> => {
  const router = inject(Router);
  const userService = inject(SneatUserService);

  // 1. Fast path: an active space is remembered (currentSpacePath() already
  //    yields `/space/{type}/{id}`, so just append the assets segment).
  const activePath = currentSpacePath();
  if (activePath) {
    return router.parseUrl(`${activePath}/assets`);
  }

  // 2. Await the user record (loads asynchronously from Firestore after auth),
  //    then redirect to the family space.
  const state = await firstValueFrom(
    userService.userState.pipe(
      filter((s) => s.status !== 'authenticating' && s.record !== undefined),
    ),
  );
  const spaces = state.record?.spaces ?? {};
  const family = Object.entries(spaces).find(
    ([, brief]) => brief.type === SpaceTypeFamily,
  );
  if (family) {
    return router.parseUrl(`/space/${SpaceTypeFamily}/${family[0]}/assets`);
  }

  // 3. No active space and no family space — render the fallback (spaces list).
  return true;
};
