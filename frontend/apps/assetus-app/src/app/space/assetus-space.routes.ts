import { assetusSpaceRoutes } from '@sneat/extension-assetus';
import { calendariusRoutes } from '@sneat/extension-calendarius';
import { contactusRoutes } from '@sneat/extension-contactus';

export const assetusAppSpaceRoutes = assetusSpaceRoutes([
  ...contactusRoutes,
  ...calendariusRoutes,
]);
