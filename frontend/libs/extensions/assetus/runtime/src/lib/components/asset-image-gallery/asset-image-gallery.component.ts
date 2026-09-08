import {
  ChangeDetectionStrategy,
  Component,
  computed,
  input,
  output,
  signal,
} from '@angular/core';
import { ILinkMediaRequest, IMediaRef } from '@sneat/extension-media-contract';
import { MediaEditorComponent, MediaImageComponent } from '@sneat/media';
import { IonButton } from '@ionic/angular/ion-button';
import { IonButtons } from '@ionic/angular/ion-buttons';
import { IonContent } from '@ionic/angular/ion-content';
import { IonHeader } from '@ionic/angular/ion-header';
import { IonModal } from '@ionic/angular/ion-modal';
import { IonTitle } from '@ionic/angular/ion-title';
import { IonToolbar } from '@ionic/angular/ion-toolbar';
import {
  AssetImageGalleryContext,
  AssetImageMedia,
  assetImageTarget,
} from './asset-image-gallery.contract';

// Entry: the existing asset detail page supplies its reload-safe spaceID and
// assetID plus the asset's imageMedia. Exit: each completed shared-media action
// persists via SneatApiService and emits the updated forward refs for the detail
// page/watch stream to refresh. Error and cancellation stay in this gallery.
@Component({
  selector: 'assetus-image-gallery',
  standalone: true,
  imports: [
    IonButton,
    IonButtons,
    IonContent,
    IonHeader,
    IonModal,
    IonTitle,
    IonToolbar,
    MediaEditorComponent,
    MediaImageComponent,
  ],
  template: `
    <section aria-label="Asset images">
      <h2>Images</h2>
      <div class="asset-image-grid">
        @for (image of images(); track image.slot) {
          <article class="asset-image-card">
            <ion-button fill="clear" (click)="previewing.set(image)">
              <sneat-media-image
                [mediaID]="image.ref.mediaID"
                [crop]="image.ref.crop"
                [target]="targetFor(image.slot)"
                [role]="attachmentRole"
                variant="thumbnail"
                [alt]="'Image for ' + assetID()"
                imageClass="asset-image-thumbnail"
              />
            </ion-button>
            <sneat-media-editor
              [target]="targetFor(image.slot)"
              [role]="attachmentRole"
              [mediaID]="image.ref.mediaID"
              (changed)="imageChanged(image.slot, $event)"
            />
          </article>
        }
      </div>

      <sneat-media-editor
        [target]="targetFor(newSlot())"
        [role]="attachmentRole"
        (changed)="imageChanged(newSlot(), $event)"
      />
    </section>

    <ion-modal
      [isOpen]="!!previewing()"
      (didDismiss)="previewing.set(undefined)"
    >
      <ng-template>
        <ion-header>
          <ion-toolbar>
            <ion-title>Asset image</ion-title>
            <ion-buttons slot="end">
              <ion-button (click)="previewing.set(undefined)">Close</ion-button>
            </ion-buttons>
          </ion-toolbar>
        </ion-header>
        <ion-content class="ion-padding">
          @if (previewing(); as image) {
            <sneat-media-image
              [mediaID]="image.ref.mediaID"
              [crop]="image.ref.crop"
              [target]="targetFor(image.slot)"
              [role]="attachmentRole"
              variant="large"
              [alt]="'Image for ' + assetID()"
              imageClass="asset-image-large"
            />
          }
        </ion-content>
      </ng-template>
    </ion-modal>
  `,
  styles: `
    .asset-image-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(9rem, 1fr));
      gap: 0.75rem;
    }
    .asset-image-card {
      display: grid;
      gap: 0.25rem;
    }
    :host ::ng-deep .asset-image-thumbnail {
      width: 100%;
      aspect-ratio: 1;
      object-fit: cover;
      border-radius: 0.5rem;
    }
    :host ::ng-deep .asset-image-large {
      width: 100%;
      height: auto;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AssetImageGalleryComponent {
  readonly spaceID = input.required<string>();
  readonly assetID = input.required<string>();
  readonly imageMedia = input<AssetImageMedia>({});
  readonly imageMediaChanged = output<AssetImageMedia>();

  readonly attachmentRole: ILinkMediaRequest['role'] = 'attachment';
  readonly previewing = signal<
    { readonly slot: string; readonly ref: IMediaRef } | undefined
  >(undefined);
  private readonly localChanges = signal<Record<string, IMediaRef | undefined>>(
    {},
  );
  readonly newSlot = signal(this.createSlot());
  readonly images = computed(() => {
    const media: Record<string, IMediaRef> = { ...this.imageMedia() };
    for (const [slot, ref] of Object.entries(this.localChanges())) {
      if (ref) media[slot] = ref;
      else delete media[slot];
    }
    return Object.entries(media)
      .map(([slot, ref]) => ({ slot, ref }))
      .sort((a, b) => a.slot.localeCompare(b.slot));
  });

  targetFor(slot: string) {
    return assetImageTarget(this.spaceID(), this.assetID(), slot);
  }

  context(): AssetImageGalleryContext {
    return {
      spaceID: this.spaceID(),
      assetID: this.assetID(),
      imageMedia: Object.fromEntries(
        this.images().map(({ slot, ref }) => [slot, ref]),
      ),
    };
  }

  imageChanged(slot: string, mediaID: string | undefined): void {
    this.localChanges.update((changes) => ({
      ...changes,
      [slot]: mediaID ? { mediaID } : undefined,
    }));
    if (mediaID && slot === this.newSlot()) this.newSlot.set(this.createSlot());
    this.imageMediaChanged.emit(this.context().imageMedia);
  }

  private createSlot(): string {
    return `image-${crypto.randomUUID()}`;
  }
}
