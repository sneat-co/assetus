import { IMediaRef, IMediaTarget } from '@sneat/extension-media-contract';

// Assetus reads imageMedia directly with the rest of the asset document. Each
// key is a stable gallery slot and is sent as IMediaTarget.parentID whenever the
// shared media service creates, removes, or restores that image link.
export type AssetImageMedia = Readonly<Record<string, IMediaRef>>;

export interface AssetImageGalleryContext {
  readonly spaceID: string;
  readonly assetID: string;
  readonly imageMedia: AssetImageMedia;
}

export const assetImageTarget = (
  spaceID: string,
  assetID: string,
  slot: string,
): IMediaTarget => ({
  scope: 'space',
  spaceID,
  type: 'asset',
  id: assetID,
  parentID: slot,
});
