import { assetusSpaceRoutes } from '@sneat/extension-assetus';
import { calendariusRoutes } from '@sneat/extension-calendarius-internal';
import { contactusRoutes } from '@sneat/extension-contactus-internal';

export const assetusAppSpaceRoutes = assetusSpaceRoutes([
  ...contactusRoutes,
  ...calendariusRoutes,
]);
