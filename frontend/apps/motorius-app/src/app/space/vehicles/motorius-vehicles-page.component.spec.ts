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
