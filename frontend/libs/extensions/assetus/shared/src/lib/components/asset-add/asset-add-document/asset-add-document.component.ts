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

// Create a "document" asset (category: 'document', extraType: 'document'),
// wiring the real IAssetDocumentExtra fields driven by the per-doc-type
// docTypeSchema(). Driving licence + insurance are offered first: together with
// the vehicle asset they are the inputs the ReQuoter car re-quote consumes (the
// insurance expiry drives the renewal reminder / re-quote prompt).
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
    {
      id: 'driving_license',
      title: 'Driving licence',
      iconName: 'car-outline',
    },
    {
      id: 'insurance',
      title: 'Insurance policy',
      iconName: 'shield-checkmark-outline',
    },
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

  // For an insurance policy: the vehicle it covers (the ReQuoter car → policy
  // link). Picked from the space's vehicle assets, loaded on demand.
  protected insuredAssetID = '';
  protected vehicleItems: ISelectItem[] = [];

  protected get documentTypeTitle(): string {
    return (
      this.documentTypes.find((t) => t.id === this.documentType)?.title ??
      'document'
    );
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
    // Clear fields the newly-selected type excludes (e.g. certificates have no
    // validity), so an excluded value can't leak into the request.
    if (this.isExcluded('validTill')) {
      this.validTill = '';
    }
    if (this.isExcluded('issuedOn')) {
      this.issuedOn = '';
    }
    // Insurance links to the vehicle it covers — load the space's vehicles for
    // the picker the first time insurance is selected.
    if (
      this.documentType === 'insurance' &&
      this.space &&
      this.vehicleItems.length === 0
    ) {
      this.loadVehicles(this.space.id);
    }
  }

  private loadVehicles(spaceID: string): void {
    this.assetService
      .watchAssets(spaceID)
      .pipe(first())
      .subscribe({
        next: (assets) => {
          this.vehicleItems = assets
            .filter((a) => a.dbo?.category === 'vehicles')
            .map((a) => ({ id: a.id, title: this.vehicleLabel(a) }));
        },
        error: (err) =>
          this.spaceParams.errorLogger.logError(
            err,
            'failed to load vehicles for the insurance link',
          ),
      });
  }

  private vehicleLabel(a: IIdAndAssetDbo): string {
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
      insuredAssetID:
        this.documentType === 'insurance'
          ? this.insuredAssetID || undefined
          : undefined,
    };
    const request = {
      asset: {
        title: this.docTitle.trim() || this.defaultTitle(),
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
