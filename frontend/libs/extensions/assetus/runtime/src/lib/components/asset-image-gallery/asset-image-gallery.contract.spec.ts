import { assetImageTarget } from './asset-image-gallery.contract';

describe('assetImageTarget', () => {
  it('uses the gallery slot as the shared target parentID', () => {
    expect(assetImageTarget('space1', 'asset1', 'image-1')).toEqual({
      scope: 'space',
      spaceID: 'space1',
      type: 'asset',
      id: 'asset1',
      parentID: 'image-1',
    });
  });
});
