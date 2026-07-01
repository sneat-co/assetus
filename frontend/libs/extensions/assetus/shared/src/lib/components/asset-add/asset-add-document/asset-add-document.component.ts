import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonButton,
  IonButtons,
  IonCard,
  IonDatetime,
  IonIcon,
  IonInput,
  IonItem,
  IonPopover,
} from '@ionic/angular/standalone';
import { ClassName, ISelectItem, SelectFromListComponent } from '@sneat/ui';
import {
  AssetCategory,
  AssetDocumentType,
  docTypeSchema,
  IAssetDboBase,
  IAssetDocumentExtra,
  IAssetExtra,
  IIdAndAssetDbo,
} from '@sneat/extension-assetus-contract';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { format, parseISO } from 'date-fns';
import { first } from 'rxjs';
import { AddAssetBaseComponent } from '../add-asset-base.component';

type DocField = 'title' | 'number' | 'issuedBy' | 'issuedOn' | 'validTill';

// Which asset categories a covered-asset document can point at, and the picker
// label to use. Insurance covers a vehicle; home insurance a property; a
// warranty covers a vehicle/appliance/gadget.
const coveredAssetConfig: Partial<
  Record<AssetDocumentType, { categories: AssetCategory[]; label: string }>
> = {
  insurance: { categories: ['vehicles'], label: 'Covered vehicle' },
  home_insurance: { categories: ['dwelling'], label: 'Covered property' },
  warranty: {
    categories: ['vehicles', 'appliances', 'electronics'],
    label: 'Covered item',
  },
};

// Create a "document" asset (category: 'document', extraType: 'document'),
// wiring the real IAssetDocumentExtra fields driven by the per-doc-type
// docTypeSchema(). Driving licence + insurance are offered first (the ReQuoter
// car re-quote inputs); warranty/home/life insurance reuse the same machinery.
@Component({
  selector: 'assetus-asset-add-document',
  templateUrl: './asset-add-document.component.html',
  providers: [
    { provide: ClassName, useValue: 'AssetAddDocumentComponent' },
    SpaceComponentBaseParams,
  ],
  imports: [
    IonCard,
    SelectFromListComponent,
    FormsModule,
    IonItem,
    IonInput,
    IonButton,
    IonButtons,
    IonIcon,
    IonPopover,
    IonDatetime,
  ],
})
export class AssetAddDocumentComponent extends AddAssetBaseComponent {
  protected documentType?: AssetDocumentType;

  // Order matters: driving licence + insurance first (ReQuoter car re-quote).
  protected readonly documentTypes: ISelectItem[] = [
    { id: 'driving_license', title: 'Driving licence', iconName: 'car-outline' },
    {
      id: 'insurance',
      title: 'Car / general insurance',
      iconName: 'shield-checkmark-outline',
    },
    { id: 'home_insurance', title: 'Home insurance', iconName: 'home-outline' },
    { id: 'warranty', title: 'Warranty', iconName: 'ribbon-outline' },
    { id: 'life_insurance', title: 'Life insurance', iconName: 'heart-circle-outline' },
    { id: 'passport', title: 'Passport', iconName: 'document-text-outline' },
    { id: 'id_card', title: 'ID card', iconName: 'card-outline' },
    {
      id: 'marriage_cert',
      title: 'Marriage certificate',
      iconName: 'heart-outline',
    },
    { id: 'birth_cert', title: 'Birth certificate', iconName: 'people-outline' },
  ];

  protected docTitle = '';
  protected number = '';
  protected countryIso2 = 'IE';
  protected issuedBy = '';
  protected issuedOn = ''; // ISO 'YYYY-MM-DD'
  protected validTill = ''; // ISO 'YYYY-MM-DD'

  // The asset this document covers (insurance → vehicle, warranty → item, …),
  // picked from the space's assets of the relevant categories, loaded on demand.
  protected coveredAssetID = '';
  protected coverableItems: ISelectItem[] = [];

  protected get documentTypeTitle(): string {
    return (
      this.documentTypes.find((t) => t.id === this.documentType)?.title ??
      'document'
    );
  }

  protected get coveredAssetLabel(): string {
    return this.documentType
      ? (coveredAssetConfig[this.documentType]?.label ?? 'Covered asset')
      : 'Covered asset';
  }

  protected get needsCoveredAsset(): boolean {
    return !!this.documentType && !!coveredAssetConfig[this.documentType];
  }

  protected isRequired(field: DocField): boolean {
    return !!docTypeSchema(this.documentType)?.fields?.[field]?.required;
  }

  protected isExcluded(field: DocField): boolean {
    return !!docTypeSchema(this.documentType)?.fields?.[field]?.exclude;
  }

  protected get canSubmit(): boolean {
    if (!this.documentType || !this.space) {
      return false;
    }
    if (this.isRequired('title') && !this.docTitle.trim()) {
      return false;
    }
    if (this.isRequired('number') && !this.number.trim()) {
      return false;
    }
    if (
      this.isRequired('issuedOn') &&
      !this.isExcluded('issuedOn') &&
      !this.issuedOn
    ) {
      return false;
    }
    if (
      this.isRequired('validTill') &&
      !this.isExcluded('validTill') &&
      !this.validTill
    ) {
      return false;
    }
    return true;
  }

  protected onDocumentTypeChanged(): void {
    // Clear fields the newly-selected type excludes.
    if (this.isExcluded('validTill')) {
      this.validTill = '';
    }
    if (this.isExcluded('issuedOn')) {
      this.issuedOn = '';
    }
    // Load the assets this document type can cover (if any) for the picker.
    this.coveredAssetID = '';
    this.coverableItems = [];
    const cfg = this.documentType && coveredAssetConfig[this.documentType];
    if (cfg && this.space) {
      this.loadCoverable(this.space.id, cfg.categories);
    }
  }

  private loadCoverable(spaceID: string, categories: AssetCategory[]): void {
    this.assetService
      .watchAssets(spaceID)
      .pipe(first())
      .subscribe({
        next: (assets) => {
          this.coverableItems = assets
            .filter((a) => categories.includes(a.dbo?.category))
            .map((a) => ({ id: a.id, title: this.assetLabel(a) }));
        },
        error: (err) =>
          this.spaceParams.errorLogger.logError(
            err,
            'failed to load coverable assets for the document link',
          ),
      });
  }

  private assetLabel(a: IIdAndAssetDbo): string {
    const dbo = a.dbo as {
      title?: string;
      name?: string;
      extra?: { make?: string; model?: string; regNumber?: string };
    };
    const makeModel = [dbo.extra?.make, dbo.extra?.model]
      .filter(Boolean)
      .join(' ');
    const reg = dbo.extra?.regNumber ? ` (${dbo.extra.regNumber})` : '';
    return (dbo.title || dbo.name || makeModel || a.id) + reg;
  }

  protected formatDate(value?: string | string[] | null): string {
    return value && !Array.isArray(value)
      ? format(parseISO(value), 'dd MMM yyyy')
      : '';
  }

  protected onDatePicked(
    field: 'issuedOn' | 'validTill',
    value?: string | string[] | null,
  ): void {
    const iso = value && !Array.isArray(value) ? value.slice(0, 10) : '';
    if (field === 'issuedOn') {
      this.issuedOn = iso;
    } else {
      this.validTill = iso;
    }
  }

  protected defaultTitle(): string {
    return this.number.trim()
      ? `${this.documentTypeTitle} ${this.number.trim()}`
      : this.documentTypeTitle;
  }

  protected submitDocumentForm(): void {
    if (!this.space) {
      throw new Error('no space context');
    }
    if (!this.documentType) {
      throw new Error('no document type');
    }
    this.isSubmitting = true;
    const covered = this.needsCoveredAsset
      ? this.coveredAssetID || undefined
      : undefined;
    const isInsurance =
      this.documentType === 'insurance' ||
      this.documentType === 'home_insurance';
    const extra: IAssetDocumentExtra = {
      docType: this.documentType,
      number: this.number.trim() || undefined,
      countryID: (this.countryIso2.trim().toUpperCase() ||
        undefined) as IAssetDocumentExtra['countryID'],
      issuedBy: this.issuedBy.trim() || undefined,
      issuedOn: this.isExcluded('issuedOn')
        ? undefined
        : this.issuedOn || undefined,
      expiresOn: this.isExcluded('validTill')
        ? undefined
        : this.validTill || undefined,
      coversAssetID: covered,
      // Keep the legacy insurance alias in sync so Firestore-direct consumers
      // reading insuredAssetID still resolve an insurance policy's vehicle.
      insuredAssetID: isInsurance ? covered : undefined,
    };
    // The backend requires a non-empty `name` for every category (see
    // dto4assetus.CreateAssetRequest.Validate); the document form collects a
    // free-text title, so mirror it into `name`.
    const title = this.docTitle.trim() || this.defaultTitle();
    const request = {
      asset: {
        name: title,
        title,
        status: 'active',
        category: 'document',
        type: this.documentType,
        possession: 'owning',
        extraType: 'document',
        extra,
      } as unknown as IAssetDboBase<'document', IAssetDocumentExtra & IAssetExtra>,
      spaceID: this.space.id,
    };
    this.createAssetAndGoToAssetPage(request, this.space);
  }
}
