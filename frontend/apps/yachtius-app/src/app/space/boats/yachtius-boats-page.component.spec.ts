import { IAssetDbo } from '@sneat/extension-assetus-contract';
import { filterBoatRows, IBoatRow } from './yachtius-boats-page.component';

function row(
  id: string,
  category: IAssetDbo['category'],
  type?: IAssetDbo['type'],
): IBoatRow {
  return {
    id,
    dbo: {
      id,
      name: id,
      category,
      type,
      condition: 'good',
      status: 'active',
      visibility: 'family',
    } as IAssetDbo,
  };
}

describe('filterBoatRows', () => {
  it('keeps only assets with category "vehicles" and type "boat"', () => {
    const rows: IBoatRow[] = [
      row('boat1', 'vehicles', 'boat'),
      row('car1', 'vehicles', 'car'),
      row('book1', 'books'),
    ];
    const result = filterBoatRows(rows);
    expect(result.map((r) => r.id)).toEqual(['boat1']);
  });

  it('returns an empty array when there are no boats', () => {
    expect(filterBoatRows([row('car1', 'vehicles', 'car')])).toEqual([]);
  });
});
