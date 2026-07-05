import { Component, EventEmitter, Input, Output } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MediaItem } from '../../../shared/models/media-item.model';

/**
 * Inline SVG placeholder used when a poster image is unavailable or fails to load.
 * Using a data URI avoids any external file dependency.
 */
const PLACEHOLDER_SVG = `data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='200' height='300' viewBox='0 0 200 300'%3E%3Crect width='200' height='300' fill='%23374151'/%3E%3Ctext x='50%25' y='45%25' dominant-baseline='middle' text-anchor='middle' font-family='sans-serif' font-size='14' fill='%239CA3AF'%3ENo%3C/text%3E%3Ctext x='50%25' y='55%25' dominant-baseline='middle' text-anchor='middle' font-family='sans-serif' font-size='14' fill='%239CA3AF'%3EPoster%3C/text%3E%3C/svg%3E`;

/**
 * MediaCardComponent displays a single MediaItem as a card.
 *
 * Inputs:
 *   - item: the MediaItem to display (required)
 *
 * Outputs:
 *   - statusChange: emits the new status when the user toggles it
 *   - ratingChange: emits the new rating (1–5) when the user selects one
 *   - deleteItem:   emits void when the user clicks the delete button
 *
 * The parent component is responsible for calling mediaService.patch() /
 * mediaService.delete() in response to these events.
 *
 * Validates: Requirements 7.2, 7.3
 */
@Component({
  selector: 'app-media-card',
  standalone: true,
  imports: [CommonModule],
  template: `
    <article
      class="group flex flex-col rounded-lg overflow-hidden bg-[#1f1f1f]
             shadow-md shadow-black/40 hover:shadow-xl hover:shadow-black/60
             hover:scale-[1.03] hover:z-10
             transition-all duration-300 ease-out"
    >
      <!-- Poster image -->
      <div class="relative w-full aspect-[2/3] bg-gray-800 overflow-hidden">
        <img
          [src]="item.poster_url || placeholderUrl"
          [alt]="item.titulo"
          (error)="onImageError($event)"
          class="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
          loading="lazy"
        />

        <!-- Gradient overlay on hover -->
        <div class="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent
                    opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>

        <!-- Status badge overlaid on the poster -->
        <span
          [class]="statusBadgeClass"
          class="absolute top-2 left-2 px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider shadow-sm"
        >
          {{ item.status }}
        </span>

        <!-- Delete button overlaid on the poster -->
        <button
          (click)="onDelete()"
          aria-label="Eliminar"
          class="absolute top-2 right-2 flex items-center justify-center w-7 h-7
                 rounded-full bg-black/70 text-gray-300 hover:bg-red-600 hover:text-white
                 opacity-0 group-hover:opacity-100
                 transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-red-500 focus:opacity-100"
        >
          <!-- × icon -->
          <svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path fill-rule="evenodd"
              d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z"
              clip-rule="evenodd"
            />
          </svg>
        </button>
      </div>

      <!-- Card body -->
      <div class="flex flex-col gap-1.5 p-3">
        <!-- Title -->
        <h3 class="text-white font-semibold text-sm leading-tight line-clamp-2" [title]="item.titulo">
          {{ item.titulo }}
        </h3>

        <!-- Type chip + Status toggle row -->
        <div class="flex items-center justify-between gap-2 mt-0.5">
          <span class="px-2 py-0.5 rounded text-[10px] font-semibold bg-white/10 text-gray-400 uppercase tracking-wider">
            {{ item.tipo === 'movie' ? 'Película' : 'Serie' }}
          </span>
          <button
            (click)="onToggleStatus()"
            [class]="statusBadgeClass"
            class="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider
                   hover:opacity-80 transition-opacity focus:outline-none focus:ring-2 focus:ring-offset-1 focus:ring-offset-[#1f1f1f]"
            [attr.aria-label]="'Cambiar estado, actualmente ' + item.status"
          >
            {{ item.status }}
          </button>
        </div>

        <!-- Rating selector (1–5) -->
        <div class="flex items-center gap-0.5 mt-1" role="group" aria-label="Valoración">
          @if (item.rating === null) {
            <span class="text-gray-600 text-xs">Sin valorar</span>
          }

          @for (star of ratingOptions; track star) {
            <button
              (click)="onRatingSelect(star)"
              [attr.aria-label]="'Valorar con ' + star + ' de 5'"
              [class]="star <= (item.rating ?? 0)
                ? 'text-yellow-400'
                : 'text-gray-700 hover:text-yellow-300'"
              class="text-base leading-none transition-colors focus:outline-none focus:ring-1 focus:ring-yellow-400 rounded"
            >
              ★
            </button>
          }
        </div>
      </div>
    </article>
  `,
})
export class MediaCardComponent {
  /** The MediaItem to display. Required. */
  @Input({ required: true }) item!: MediaItem;

  /** Emits the new status when the user toggles it. */
  @Output() statusChange = new EventEmitter<'pendiente' | 'visto'>();

  /** Emits the new rating (1–5) when the user selects one. */
  @Output() ratingChange = new EventEmitter<number>();

  /** Emits void when the user clicks the delete button. */
  @Output() deleteItem = new EventEmitter<void>();

  /** Inline SVG data URI used as a fallback poster. */
  readonly placeholderUrl = PLACEHOLDER_SVG;

  /** Star rating options 1–5. */
  readonly ratingOptions = [1, 2, 3, 4, 5] as const;

  /** Tailwind classes for the status badge, derived from item.status. */
  get statusBadgeClass(): string {
    return this.item.status === 'visto'
      ? 'bg-green-600 text-white'
      : 'bg-yellow-500 text-black';
  }

  /** Replaces a broken poster image with the inline SVG placeholder. */
  onImageError(event: Event): void {
    const img = event.target as HTMLImageElement;
    if (img.src !== this.placeholderUrl) {
      img.src = this.placeholderUrl;
    }
  }

  /** Toggles the status between 'pendiente' and 'visto'. */
  onToggleStatus(): void {
    const next: 'pendiente' | 'visto' = this.item.status === 'visto' ? 'pendiente' : 'visto';
    this.statusChange.emit(next);
  }

  /** Emits the selected rating. */
  onRatingSelect(rating: number): void {
    this.ratingChange.emit(rating);
  }

  /** Emits the delete event. */
  onDelete(): void {
    this.deleteItem.emit();
  }
}
