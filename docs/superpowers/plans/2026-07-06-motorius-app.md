# Motorius.app Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship `motorius-app` — a branded, vehicles-filtered standalone Angular/Ionic app over the existing `assetus` extension — booting locally with a Vehicles cockpit (household vehicle list + "What's due" renewals panel).

**Architecture:** A new nx app `apps/motorius-app` in the **assetus frontend workspace** (`~/projects/sneat-co/assetus/frontend`), cloned from `apps/assetus-app`. It reuses assetus source libs (`ASSET_SERVICE`, `assetusRoutes`, pages) via `provideAssetusInternal()` — no new domain model, service, or backend. The only genuinely-new UI is one space-scoped smart component, `MotoriusVehiclesPageComponent`, mounted at `space/:spaceType/:spaceID/vehicles`.

**Tech Stack:** Angular 21 (standalone), Ionic Angular standalone, nx, Firebase (shared `sneat-eur3-1`), RxJS signals, vitest (unit), Playwright/Cypress-style e2e (mirrors `assetus-app-e2e`).

## Global Constraints

- **Working directory:** all paths are relative to `~/projects/sneat-co/assetus/frontend`. Work on git branch `motorius-app` (already created; the design doc is committed there).
- **No new domain code:** do NOT create `motorius` contract/shared/internal libs, new DTOs, new `ASSET_SERVICE` methods, or backend routes. Consume `@sneat/extension-assetus-*` only.
- **Reuse, don't fork:** the vehicles list, renewals, add/edit/detail all reuse existing assetus service methods (`watchAssets`, `getRenewals`) and routes (`assetusRoutes`).
- **appId cast:** `'motorius'` is not yet in `@sneat/core`'s `SneatApp` union — use `appId: 'motorius' as SneatApp` exactly as `assetus-app` casts `'assetus'`.
- **Base href stays `/`:** the `/pwa/` mount is a deploy-time Cloudflare-Worker concern (deferred), NOT set in the app build — identical to `assetus-app`.
- **Shared Firebase:** reuse project `sneat-eur3-1`, `authDomain: 'sneat.app'`, `signInMethod: 'popup'` (copy `assetus-app`'s env verbatim, renamed).
- **Commit after every task** with `git -c commit.gpgsign=false commit`. Trailer footer:
  ```
  Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>
  Claude-Session: https://claude.ai/code/session_01TcWqJS7pcgN8hriUqUUqgM
  ```

---

## File Structure

New app `apps/motorius-app/` (mirrors `apps/assetus-app/`):

- `project.json` — nx project `motorius-app`, prefix `motorius`, tags `type:app`,`scope:assetus`; outputPath `dist/apps/motorius-app`.
- `src/main.ts` — bootstrap; `provideAssetusInternal/Contactus/Calendarius`; `appId:'motorius'`.
- `src/index.html`, `src/styles.scss`, `src/register-ionicons.ts` — cloned; `<base href="/">`, `<motorius-root>`.
- `src/environments/environment.ts` — `motoriusAppEnvironmentConfig` (renamed clone).
- `src/app/app.ts` — root shell; selector `motorius-root`; title "Motorius.app"; menu link `/vehicles`.
- `src/app/app.routes.ts` — `''`→`vehicles`; `vehicles` app-home (spaces list + `spaceHomeRedirectGuard('vehicles')`); `space/:spaceType/:spaceID`; `signed-out`; `my`.
- `src/app/home/motorius-home-page.component.ts` (+ `.spec.ts`) — cloned spaces-list fallback home.
- `src/app/my/my-profile-page.component.ts` — cloned verbatim.
- `src/app/space/motorius-space.routes.ts` — mounts the new `vehicles` route + `assetusRoutes` + contactus + calendarius.
- `src/app/space/vehicles/motorius-vehicles-page.component.ts` (+ `.spec.ts`) — **the one new component** (cockpit).
- `tsconfig*.json`, `vitest.config.ts`, `eslint.config.mjs`, `public/` — cloned, paths retargeted.

`apps/motorius-app-e2e/` — cloned from `apps/assetus-app-e2e/` (Task 3).

---

## Task 1: Scaffold `motorius-app` shell (clone `assetus-app`)

**Files:**
- Create: `apps/motorius-app/**` (clone of `apps/assetus-app/**`, excluding e2e)
- Modify (post-clone): `project.json`, `src/main.ts`, `src/index.html`, `src/app/app.ts`, `src/app/app.routes.ts`, `src/environments/environment.ts`, `src/app/space/motorius-space.routes.ts`, `src/app/home/motorius-home-page.component.ts`

**Interfaces:**
- Consumes: `getStandardSneatProviders`, `provideAppInfo`, `provideRolesByType` (`@sneat/app`); `provideAssetusInternal` (`@sneat/extension-assetus-internal`); `provideContactusInternal`/`contactusRoutes` (`@sneat/extension-contactus-internal`); `provideCalendariusInternal`/`calendariusRoutes` (`@sneat/extension-calendarius-internal`); `assetusRoutes`, `AssetusSpaceMenuComponent` (`@sneat/extension-assetus-shared`); `spaceHomeRedirectGuard` (`@sneat/space-services`).
- Produces: nx project `motorius-app` that builds; `motoriusAppEnvironmentConfig`; a `vehicles` app-home route; a space route tree awaiting the `vehicles` child (Task 2 mounts the cockpit there).

- [ ] **Step 1: Clone the app directory (not e2e)**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
cp -R apps/assetus-app apps/motorius-app
rm -rf apps/motorius-app/node_modules apps/motorius-app/.angular apps/motorius-app/dist
# rename the assetus-specific source files
git -C . mv apps/motorius-app/src/app/home/assetus-home-page.component.ts apps/motorius-app/src/app/home/motorius-home-page.component.ts 2>/dev/null || mv apps/motorius-app/src/app/home/assetus-home-page.component.ts apps/motorius-app/src/app/home/motorius-home-page.component.ts
mv apps/motorius-app/src/app/home/assetus-home-page.component.spec.ts apps/motorius-app/src/app/home/motorius-home-page.component.spec.ts
mv apps/motorius-app/src/app/space/assetus-space.routes.ts apps/motorius-app/src/app/space/motorius-space.routes.ts
```
Expected: `apps/motorius-app/` exists with renamed home + space-routes files.

- [ ] **Step 2: Retarget `project.json`**

Replace `apps/motorius-app/project.json` name + output paths. Apply exactly:
```bash
cd ~/projects/sneat-co/assetus/frontend
sed -i '' \
  -e 's#"name": "assetus-app"#"name": "motorius-app"#' \
  -e 's#"prefix": "assetus"#"prefix": "motorius"#' \
  -e 's#apps/assetus-app#apps/motorius-app#g' \
  -e 's#dist/apps/assetus-app#dist/apps/motorius-app#g' \
  apps/motorius-app/project.json
```
Then bulk-retarget the remaining `assetus-app` path references in the cloned config files:
```bash
grep -rl 'assetus-app' apps/motorius-app --include='*.json' --include='*.ts' --include='*.mjs' \
  | grep -vE 'assetus-app-e2e' \
  | xargs sed -i '' 's#apps/assetus-app#apps/motorius-app#g'
```
Expected: no `apps/assetus-app` path remains inside `apps/motorius-app` (`grep -r 'apps/assetus-app' apps/motorius-app` → empty).

- [ ] **Step 3: Rename the environment export**

Replace `apps/motorius-app/src/environments/environment.ts` so the export is `motoriusAppEnvironmentConfig` (keep the firebaseConfig + authDomain + popup verbatim):
```bash
cd ~/projects/sneat-co/assetus/frontend
sed -i '' 's#assetusAppEnvironmentConfig#motoriusAppEnvironmentConfig#g' apps/motorius-app/src/environments/environment.ts
```
Expected: `grep motoriusAppEnvironmentConfig apps/motorius-app/src/environments/environment.ts` matches.

- [ ] **Step 4: Rewrite `src/main.ts`**

Replace the whole file `apps/motorius-app/src/main.ts` with:
```ts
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
```
Expected: file saved; imports resolve (verified at Step 9 build).

- [ ] **Step 5: Update `src/app/app.ts` branding**

In `apps/motorius-app/src/app/app.ts` apply:
```bash
cd ~/projects/sneat-co/assetus/frontend
sed -i '' \
  -e "s#selector: 'assetus-root'#selector: 'motorius-root'#" \
  -e "s#Assetus.app#Motorius.app#g" \
  -e "s#'/assets'#'/vehicles'#g" \
  -e "s#startsWith('/space/')#startsWith('/space/')#" \
  apps/motorius-app/src/app/app.ts
```
Expected: `app.ts` selector is `motorius-root`, title text "Motorius.app", menu `routerLink` `/vehicles`.

- [ ] **Step 6: Update `src/index.html` root tag**

```bash
cd ~/projects/sneat-co/assetus/frontend
sed -i '' -e 's#assetus-root#motorius-root#g' -e 's#Assetus#Motorius#g' apps/motorius-app/src/index.html
```
Expected: `<motorius-root>` present; `<base href="/" />` unchanged.

- [ ] **Step 7: Rewrite `src/app/app.routes.ts`**

Replace the whole file with (mirrors assetus-app, `assets`→`vehicles`, home component renamed):
```ts
import { Route } from '@angular/router';
import { AuthGuard } from '@angular/fire/auth-guard';
import { redirectToLoginIfNotSignedIn } from '@sneat/auth-core';
import { spaceHomeRedirectGuard } from '@sneat/space-services';

export const appRoutes: Route[] = [
  {
    // '/' is served by the marketing landing; the app home lives at a real path.
    path: '',
    pathMatch: 'full',
    redirectTo: 'vehicles',
  },
  {
    // App "home". Signed-in users are redirected to their active space's
    // vehicles cockpit by spaceHomeRedirectGuard('vehicles'); the spaces-list
    // here renders only as a fallback for users with no space yet.
    path: 'vehicles',
    loadComponent: () =>
      import('./home/motorius-home-page.component').then(
        (m) => m.MotoriusHomePageComponent,
      ),
    canActivate: [AuthGuard, spaceHomeRedirectGuard('vehicles')],
    data: {
      title: 'My vehicles',
      authGuardPipe: () => redirectToLoginIfNotSignedIn,
    },
  },
  {
    path: 'space/:spaceType/:spaceID',
    loadChildren: () =>
      import('./space/motorius-space.routes').then((m) => m.motoriusSpaceRoutes),
  },
  {
    path: 'signed-out',
    pathMatch: 'full',
    redirectTo: 'login',
  },
  {
    path: 'my',
    loadComponent: () =>
      import('./my/my-profile-page.component').then(
        (m) => m.MyProfilePageComponent,
      ),
    canActivate: [AuthGuard],
    data: { title: 'My profile', authGuardPipe: () => redirectToLoginIfNotSignedIn },
  },
];
```
Expected: references `MotoriusHomePageComponent` + `motoriusSpaceRoutes` (renamed next steps).

- [ ] **Step 8: Rename the home component class + update space routes**

In `apps/motorius-app/src/app/home/motorius-home-page.component.ts` and its `.spec.ts`, rename the class:
```bash
cd ~/projects/sneat-co/assetus/frontend
sed -i '' 's#AssetusHomePageComponent#MotoriusHomePageComponent#g' \
  apps/motorius-app/src/app/home/motorius-home-page.component.ts \
  apps/motorius-app/src/app/home/motorius-home-page.component.spec.ts
sed -i '' "s#'assetus-home-page'#'motorius-home-page'#g" apps/motorius-app/src/app/home/motorius-home-page.component.ts
```
Then replace `apps/motorius-app/src/app/space/motorius-space.routes.ts` with (adds the `vehicles` child + default redirect, keeps the reused route sets):
```ts
import { Route } from '@angular/router';
import {
  assetusRoutes,
  AssetusSpaceMenuComponent,
} from '@sneat/extension-assetus-shared';
import { contactusRoutes } from '@sneat/extension-contactus-internal';
import { calendariusRoutes } from '@sneat/extension-calendarius-internal';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, motorius space shell. Provides SpaceComponentBaseParams to all children,
// mounts the new Vehicles cockpit at 'vehicles', then reuses the assetus routes
// (assets/asset/new-asset/…) plus the shared contacts + calendar pages.
export const motoriusSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        path: '',
        component: AssetusSpaceMenuComponent,
        outlet: 'menu',
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'vehicles',
      },
      {
        path: 'vehicles',
        data: { title: 'Vehicles' },
        loadComponent: () =>
          import('./vehicles/motorius-vehicles-page.component').then(
            (m) => m.MotoriusVehiclesPageComponent,
          ),
      },
      ...assetusRoutes,
      ...contactusRoutes,
      ...calendariusRoutes,
    ],
  },
];
```
Expected: file references `./vehicles/motorius-vehicles-page.component` (created in Task 2). Build will fail until Task 2 — that is expected; this task's build gate (Step 9) temporarily stubs it.

- [ ] **Step 9: Create a minimal cockpit stub so the shell builds**

Create `apps/motorius-app/src/app/space/vehicles/motorius-vehicles-page.component.ts` with a minimal placeholder (Task 2 replaces the body with real logic + tests):
```ts
import { Component } from '@angular/core';
import { IonContent, IonHeader, IonTitle, IonToolbar } from '@ionic/angular/standalone';

@Component({
  selector: 'motorius-vehicles-page',
  template: `<ion-header><ion-toolbar><ion-title>Vehicles</ion-title></ion-toolbar></ion-header><ion-content></ion-content>`,
  imports: [IonHeader, IonToolbar, IonTitle, IonContent],
})
export class MotoriusVehiclesPageComponent {}
```
Expected: file created.

- [ ] **Step 10: Build the app**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx build motorius-app --configuration=development 2>&1 | tail -20
```
Expected: `Successfully ran target build for project motorius-app` (or Angular "Application bundle generation complete"). Fix any unresolved import/path before proceeding.

- [ ] **Step 11: Lint**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx lint motorius-app 2>&1 | tail -15
```
Expected: `Successfully ran target lint`. Fix lint errors introduced by the clone (e.g. unused imports) before committing.

- [ ] **Step 12: Commit**

```bash
cd ~/projects/sneat-co/assetus
git add frontend/apps/motorius-app
git -c commit.gpgsign=false commit -m "feat(motorius): scaffold motorius-app shell over assetus

Clone of assetus-app: reuses provideAssetusInternal/Contactus/Calendarius and
assetusRoutes; app home at /vehicles; space route tree with a 'vehicles' child
(cockpit stub, implemented next). No new domain code.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01TcWqJS7pcgN8hriUqUUqgM"
```

---

## Task 2: `MotoriusVehiclesPageComponent` — the Vehicles cockpit (TDD)

**Files:**
- Modify: `apps/motorius-app/src/app/space/vehicles/motorius-vehicles-page.component.ts` (replace the Task-1 stub)
- Create: `apps/motorius-app/src/app/space/vehicles/motorius-vehicles-page.component.spec.ts`

**Interfaces:**
- Consumes: `ASSET_SERVICE`/`IAssetService` (`watchAssets(spaceID): Observable<IIdAndAssetDbo[]>`, `getRenewals(spaceID, withinDays): Observable<IRenewalsResponse>`), `IAssetDbo`, `IRenewalItem` (`@sneat/extension-assetus-contract`); `SpaceBaseComponent`, `SpaceComponentBaseParams` (`@sneat/space-components`); `SpaceServiceModule` (`@sneat/space-services`); `ClassName` (`@sneat/ui`).
- Produces: exported pure helper `filterVehicleRows(rows): IVehicleRow[]` and the `MotoriusVehiclesPageComponent` mounted at `space/:type/:id/vehicles`.

- [ ] **Step 1: Write the failing test for the vehicles filter**

Create `apps/motorius-app/src/app/space/vehicles/motorius-vehicles-page.component.spec.ts`:
```ts
import { IAssetDbo } from '@sneat/extension-assetus-contract';
import { filterVehicleRows, IVehicleRow } from './motorius-vehicles-page.component';

function row(id: string, category: IAssetDbo['category']): IVehicleRow {
  return {
    id,
    dbo: {
      id,
      name: id,
      category,
      condition: 'good',
      status: 'active',
      visibility: 'family',
    } as IAssetDbo,
  };
}

describe('filterVehicleRows', () => {
  it('keeps only assets whose category is "vehicles"', () => {
    const rows: IVehicleRow[] = [
      row('car1', 'vehicles'),
      row('book1', 'books'),
      row('van1', 'vehicles'),
      row('phone1', 'electronics'),
    ];
    const result = filterVehicleRows(rows);
    expect(result.map((r) => r.id)).toEqual(['car1', 'van1']);
  });

  it('returns an empty array when there are no vehicles', () => {
    expect(filterVehicleRows([row('book1', 'books')])).toEqual([]);
  });
});
```

- [ ] **Step 2: Run the test — verify it fails**

Run (vitest; pass the spec name as a positional filter after `--`):
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx test motorius-app -- motorius-vehicles-page 2>&1 | tail -20
```
Expected: FAIL — `filterVehicleRows` is not exported (the stub has no such export). If the `--` filter is not honored by the executor, run `npx nx test motorius-app` (whole project) and read the `motorius-vehicles-page` result.

- [ ] **Step 3: Implement the component (replaces the Task-1 stub)**

Replace `apps/motorius-app/src/app/space/vehicles/motorius-vehicles-page.component.ts` with:
```ts
import { Component, inject, signal } from '@angular/core';
import {
  IonBadge,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonIcon,
  IonItem,
  IonLabel,
  IonList,
  IonListHeader,
  IonMenuButton,
  IonNote,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { SpaceServiceModule } from '@sneat/space-services';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { Subscription } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import {
  ASSET_SERVICE,
  IAssetDbo,
  IAssetService,
  IRenewalItem,
} from '@sneat/extension-assetus-contract';

export interface IVehicleRow {
  id: string;
  dbo: IAssetDbo;
}

// Pure filter for the household vehicle list — exported so it is unit-tested
// without a TestBed. Keeps only assets whose category is 'vehicles'.
export function filterVehicleRows(
  rows: readonly IVehicleRow[],
): IVehicleRow[] {
  return rows.filter((r) => r.dbo.category === 'vehicles');
}

// The Motorius cockpit: the space's vehicles (assetus assets, category=vehicles)
// plus a "What's due" renewals panel from assetService.getRenewals(). Reuses the
// assetus ASSET_SERVICE + routes for every drill-in; owns no data of its own.
@Component({
  selector: 'motorius-vehicles-page',
  templateUrl: './motorius-vehicles-page.component.html',
  imports: [
    SpaceServiceModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonMenuButton,
    IonButton,
    IonIcon,
    IonContent,
    IonList,
    IonListHeader,
    IonItem,
    IonLabel,
    IonNote,
    IonBadge,
  ],
  providers: [
    { provide: ClassName, useValue: 'MotoriusVehiclesPageComponent' },
    SpaceComponentBaseParams,
  ],
})
export class MotoriusVehiclesPageComponent extends SpaceBaseComponent {
  private readonly assetService: IAssetService = inject(ASSET_SERVICE);

  protected readonly $vehicles = signal<IVehicleRow[]>([]);
  protected readonly $renewals = signal<IRenewalItem[]>([]);

  private vehiclesSub?: Subscription;
  private renewalsSub?: Subscription;

  constructor() {
    super();
    this.spaceIDChanged$
      .pipe(takeUntil(this.destroyed$))
      .subscribe((spaceID) => {
        this.watchVehicles(spaceID);
        this.loadRenewals(spaceID);
      });
  }

  private watchVehicles(spaceID?: string): void {
    this.vehiclesSub?.unsubscribe();
    if (!spaceID) {
      this.$vehicles.set([]);
      return;
    }
    this.vehiclesSub = this.assetService
      .watchAssets(spaceID)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (rows) => this.$vehicles.set(filterVehicleRows(rows)),
        error: this.errorLogger.logErrorHandler('Failed to watch vehicles'),
      });
  }

  private loadRenewals(spaceID?: string): void {
    this.renewalsSub?.unsubscribe();
    if (!spaceID) {
      this.$renewals.set([]);
      return;
    }
    this.renewalsSub = this.assetService
      .getRenewals(spaceID, 90)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (resp) => this.$renewals.set(resp.renewals),
        error: this.errorLogger.logErrorHandler('Failed to load renewals'),
      });
  }

  protected goVehicle(row: IVehicleRow): void {
    this.navigateForwardToSpacePage(`asset/${row.id}`, {
      state: { asset: row.dbo, space: this.space },
    }).catch(this.errorLogger.logErrorHandler('Failed to open vehicle'));
  }

  protected goRenewal(item: IRenewalItem): void {
    this.navigateForwardToSpacePage(`asset/${item.assetID}`).catch(
      this.errorLogger.logErrorHandler('Failed to open asset'),
    );
  }

  protected newVehicle(): void {
    this.navigateForwardToSpacePage('new-asset').catch(
      this.errorLogger.logErrorHandler('Failed to open new vehicle page'),
    );
  }
}
```

- [ ] **Step 4: Create the template**

Create `apps/motorius-app/src/app/space/vehicles/motorius-vehicles-page.component.html`:
```html
<ion-header>
  <ion-toolbar>
    <ion-buttons slot="start">
      <ion-menu-button />
    </ion-buttons>
    <ion-title>Vehicles</ion-title>
    <ion-buttons slot="end">
      <ion-button (click)="newVehicle()">
        <ion-icon name="add" slot="icon-only" />
      </ion-button>
    </ion-buttons>
  </ion-toolbar>
</ion-header>

<ion-content class="ion-padding">
  @if ($renewals().length) {
    <ion-list>
      <ion-list-header>What's due</ion-list-header>
      @for (r of $renewals(); track r.assetID + r.kind + r.dueOn) {
        <ion-item button (click)="goRenewal(r)">
          <ion-label>
            <h3>{{ r.assetName || 'Vehicle' }}</h3>
            <p>{{ r.kind }}</p>
          </ion-label>
          <ion-note slot="end">{{ r.dueOn }}</ion-note>
        </ion-item>
      }
    </ion-list>
  }

  <ion-list>
    <ion-list-header>My vehicles</ion-list-header>
    @for (v of $vehicles(); track v.id) {
      <ion-item button (click)="goVehicle(v)">
        <ion-label>
          <h3>{{ v.dbo.name }}</h3>
          <p>{{ v.dbo.type }}</p>
        </ion-label>
        <ion-badge slot="end">{{ v.dbo.condition }}</ion-badge>
      </ion-item>
    } @empty {
      <ion-item>
        <ion-label>
          <p>No vehicles yet.</p>
        </ion-label>
        <ion-button slot="end" (click)="newVehicle()">Add vehicle</ion-button>
      </ion-item>
    }
  </ion-list>
</ion-content>
```

- [ ] **Step 5: Run the unit test — verify it passes**

Run (vitest):
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx test motorius-app -- motorius-vehicles-page 2>&1 | tail -20
```
Expected: PASS (both `filterVehicleRows` tests). If the filter is not honored, run `npx nx test motorius-app` and confirm the whole app suite (incl. the cloned home spec) is green.

- [ ] **Step 6: Build to confirm the component + template compile**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx build motorius-app --configuration=development 2>&1 | tail -12
```
Expected: build succeeds (template refs `$vehicles`/`$renewals`/handlers all resolve).

- [ ] **Step 7: Lint**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx lint motorius-app 2>&1 | tail -10
```
Expected: `Successfully ran target lint`.

- [ ] **Step 8: Commit**

```bash
cd ~/projects/sneat-co/assetus
git add frontend/apps/motorius-app/src/app/space/vehicles
git -c commit.gpgsign=false commit -m "feat(motorius): Vehicles cockpit page (list + What's-due renewals)

MotoriusVehiclesPageComponent: watchAssets filtered to category=vehicles +
getRenewals(90) panel, over the assetus ASSET_SERVICE. Pure filterVehicleRows
unit-tested. Drill-ins reuse assetusRoutes.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01TcWqJS7pcgN8hriUqUUqgM"
```

---

## Task 3: e2e smoke — `motorius-app-e2e` (clone of `assetus-app-e2e`)

> Requires the Firebase emulators + the assetus backend, exactly as `assetus-app-e2e` does. If the emulator harness is unavailable in the working environment, mark this task blocked and rely on Task 2's unit test + a manual `nx serve motorius-app` smoke (see Definition of Done).

**Files:**
- Create: `apps/motorius-app-e2e/**` (clone of `apps/assetus-app-e2e/**`)
- Modify: the cloned config to target `motorius-app`; add/trim to one vehicles-cockpit spec.

**Interfaces:**
- Consumes: the running `motorius-app` dev server + Firebase emulators + seed (`apps/assetus-app-e2e/src/support/seed.mjs`).
- Produces: `nx e2e motorius-app-e2e` running the vehicles-cockpit smoke.

- [ ] **Step 1: Clone the e2e project**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
cp -R apps/assetus-app-e2e apps/motorius-app-e2e
rm -rf apps/motorius-app-e2e/node_modules apps/motorius-app-e2e/dist apps/motorius-app-e2e/.nx
grep -rl 'assetus-app' apps/motorius-app-e2e --include='*.json' --include='*.ts' --include='*.mjs' \
  | xargs sed -i '' 's#assetus-app-e2e#motorius-app-e2e#g; s#assetus-app#motorius-app#g'
```
Expected: `apps/motorius-app-e2e/project.json` name is `motorius-app-e2e` and its `devServerTarget`/`baseUrl` point at `motorius-app`.

- [ ] **Step 2: Point the smoke spec at the cockpit**

Edit the cloned CRUD spec (`apps/motorius-app-e2e/src/asset-crud.crud.spec.ts`, renamed if desired) so, after sign-in and space selection, it navigates to `/space/:type/:id/vehicles`, adds a vehicle via the reused new-asset flow, and asserts the vehicle appears under "My vehicles". Keep it to ONE happy-path spec; reuse the existing seed + sign-in helpers unchanged. (Full selectors follow the existing spec's helpers — do not invent new page objects.)

- [ ] **Step 3: Run the e2e (if emulators available)**

Run:
```bash
cd ~/projects/sneat-co/assetus/frontend
npx nx e2e motorius-app-e2e 2>&1 | tail -30
```
Expected: the one vehicles-cockpit spec passes. If the emulator harness is not present, record this task as blocked (see the note above) and proceed to Definition of Done.

- [ ] **Step 4: Commit**

```bash
cd ~/projects/sneat-co/assetus
git add frontend/apps/motorius-app-e2e
git -c commit.gpgsign=false commit -m "test(motorius): e2e vehicles-cockpit smoke (clone of assetus-app-e2e)

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01TcWqJS7pcgN8hriUqUUqgM"
```

---

## Definition of Done (MVP)

- `nx build motorius-app` and `nx lint motorius-app` are green.
- `nx test motorius-app` (the `filterVehicleRows` specs) is green.
- Manual smoke: `nx serve motorius-app` boots; against Firebase emulators a signed-in user with a space lands on `/space/:type/:id/vehicles`, sees their vehicles (filtered to `category==='vehicles'`) + a "What's due" panel, and "Add vehicle" opens the reused new-asset flow.
- The existing `assetus-app` + assetus lib suites are unaffected (no assetus lib was modified).
- Deployment to `motorius.app/pwa` is a tracked **follow-up** (Cloudflare Worker routing `/pwa/*`→app, `/*`→landing), not part of this plan.

## Post-MVP follow-ups (out of scope here)

- Register `'motorius'` in `@sneat/core`'s `SneatApp` union (removes the `as SneatApp` cast).
- Swap the vehicle `ion-item`s for the richer `assetus-vehicle-card` (needs `IAssetVehicleContext` construction).
- Motorius-branded space menu + theme colours from the landing's `tokens.css`.
- Deploy `motorius-app` to `motorius.app/pwa`.
- Apply the same pattern to **Yachtius** (adds real gaps: safety-gear sub-assets, haul-out/winterisation plan, voyage log).
