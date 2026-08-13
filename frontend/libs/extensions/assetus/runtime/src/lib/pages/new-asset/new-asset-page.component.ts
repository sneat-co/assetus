import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonBackButton,
  IonButtons,
  IonCard,
  IonContent,
  IonHeader,
  IonIcon,
  IonItem,
  IonItemDivider,
  IonLabel,
  IonList,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import {
  AssetAddApplianceComponent,
  AssetAddDigitalAssetComponent,
  AssetAddDocumentComponent,
  AssetAddDwellingComponent,
  AssetAddElectronicsComponent,
  AssetAddGameComponent,
  AssetAddSportsEquipmentComponent,
  AssetAddUtilityComponent,
  AssetAddValuableComponent,
  AssetAddVehicleComponent,
} from '../../components';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { SpaceServiceModule } from '@sneat/space-services';
import { ClassName } from '@sneat/ui';
import { AssetCategory } from '@sneat/extension-assetus-contract';

interface INewAssetCategory {
  readonly id: AssetCategory;
  readonly title: string;
  readonly iconName: string;
}

interface INewAssetCategoryGroup {
  readonly title: string;
  readonly categories: INewAssetCategory[];
}

// "New asset" wizard: pick an asset kind (grouped icon picker), then render
// the matching asset-add-* component inline. Ported from the legacy
// `new-asset` page; the legacy `legacy mod-assetus-core` `IAssetCategory` is
// replaced with the MVP `AssetCategory` ids ('vehicles', 'dwelling', …).
@Component({
  imports: [
    FormsModule,
    SpaceServiceModule,
    AssetAddDocumentComponent,
    AssetAddVehicleComponent,
    AssetAddDwellingComponent,
    AssetAddApplianceComponent,
    AssetAddElectronicsComponent,
    AssetAddGameComponent,
    AssetAddUtilityComponent,
    AssetAddValuableComponent,
    AssetAddDigitalAssetComponent,
    AssetAddSportsEquipmentComponent,
    IonHeader,
    IonToolbar,
    IonButtons,
    IonBackButton,
    IonTitle,
    IonContent,
    IonCard,
    IonItem,
    IonItemDivider,
    IonLabel,
    IonList,
    IonIcon,
  ],
  providers: [
    { provide: ClassName, useValue: 'NewAssetPageComponent' },
    SpaceComponentBaseParams,
  ],
  selector: 'assetus-new-asset-page',
  templateUrl: './new-asset-page.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NewAssetPageComponent extends SpaceBaseComponent {
  protected readonly category = signal<INewAssetCategory | undefined>(
    undefined,
  );

  // Grouped so the picker reads as a short catalogue rather than a flat list.
  // Each entry routes to its own dedicated asset-add-* form.
  public groups: INewAssetCategoryGroup[] = [
    {
      title: 'Vehicles',
      categories: [
        { id: 'vehicles', title: 'Vehicle', iconName: 'car-outline' },
      ],
    },
    {
      title: 'Property',
      categories: [
        { id: 'dwelling', title: 'Real estate', iconName: 'home-outline' },
      ],
    },
    {
      title: 'Electronics',
      categories: [
        {
          id: 'electronics',
          title: 'Electronics',
          iconName: 'hardware-chip-outline',
        },
        {
          id: 'appliances',
          title: 'Appliance',
          iconName: 'thermometer-outline',
        },
        {
          id: 'utility',
          title: 'Utility / service',
          iconName: 'flash-outline',
        },
      ],
    },
    {
      title: 'Valuables',
      categories: [
        { id: 'valuables', title: 'Valuable', iconName: 'diamond-outline' },
        {
          id: 'sports_equipment',
          title: 'Sports equipment',
          iconName: 'bicycle-outline',
        },
        {
          id: 'games',
          title: 'Game',
          iconName: 'game-controller-outline',
        },
      ],
    },
    {
      title: 'Other',
      categories: [
        {
          id: 'document',
          title: 'Document',
          iconName: 'document-text-outline',
        },
        {
          id: 'digital_asset',
          title: 'Digital asset',
          iconName: 'globe-outline',
        },
      ],
    },
  ];

  // Flat list kept for the deep-link (`history.state.assetType`) lookup below.
  public get categories(): INewAssetCategory[] {
    return this.groups.flatMap((g) => g.categories);
  }

  constructor() {
    super();
    const assetType =
      this.route.snapshot.paramMap.get('assetType') ||
      (window.history.state?.['assetType'] as string | undefined);
    if (assetType) {
      const normalizedAssetType = this.normalizeAssetType(assetType);
      this.category.set(
        this.categories.find((c) => c.id === normalizedAssetType),
      );
    }
  }

  // Keep old callers working while making the category-specific URL canonical.
  // Legacy code used singular `vehicle` and human-facing `property` aliases.
  private normalizeAssetType(assetType: string): AssetCategory {
    switch (assetType) {
      case 'vehicle':
      case 'car':
        return 'vehicles';
      case 'property':
      case 'house':
      case 'real-estate':
        return 'dwelling';
      default:
        return assetType as AssetCategory;
    }
  }

  public selectCategory(category: INewAssetCategory): void {
    this.category.set(category);
  }
}
