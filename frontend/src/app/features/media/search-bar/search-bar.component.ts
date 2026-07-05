import {
  Component,
  DestroyRef,
  EventEmitter,
  Output,
  inject,
  signal,
} from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormControl } from '@angular/forms';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import {
  debounceTime,
  distinctUntilChanged,
  filter,
  switchMap,
  tap,
  catchError,
} from 'rxjs/operators';
import { of } from 'rxjs';
import { MediaService } from '../../../core/services/media.service';
import { SearchResult } from '../../../shared/models/media-item.model';

/**
 * SearchBar component — Requirements 5.1, 5.2, 5.3, 5.4, 5.5
 *
 * Standalone component that provides a debounced search input backed by
 * MediaService.search(). Results are displayed in a dropdown list; clicking
 * a result emits the (addItem) output so the parent can call
 * mediaService.create().
 *
 * RxJS pipeline:
 *   debounceTime(400) → distinctUntilChanged → tap (clear if < 2 chars)
 *   → filter (>= 2 chars) → tap (set loading) → switchMap → catchError
 *   → takeUntilDestroyed
 */
@Component({
  selector: 'app-search-bar',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  template: `
    <div class="relative w-full">
      <!-- Search input -->
      <div class="relative">
        <!-- Search icon -->
        <span
          class="pointer-events-none absolute inset-y-0 left-4 flex items-center text-gray-500"
          aria-hidden="true"
        >
          <svg
            class="h-5 w-5"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M21 21l-4.35-4.35M17 11A6 6 0 1 1 5 11a6 6 0 0 1 12 0z"
            />
          </svg>
        </span>

        <input
          type="search"
          [formControl]="searchControl"
          placeholder="Buscar película o serie…"
          autocomplete="off"
          aria-label="Buscar película o serie"
          class="w-full rounded-xl border border-white/10 bg-white/5 py-3 pl-12 pr-12
                 text-white placeholder-gray-600 text-sm
                 focus:border-[#e50914] focus:outline-none focus:ring-2 focus:ring-[#e50914]/30
                 focus:bg-white/[0.07] transition-all duration-200"
        />

        <!-- Clear button (right side of input) -->
        @if (searchControl.value) {
          <button
            type="button"
            (click)="searchControl.setValue('')"
            class="absolute inset-y-0 right-10 flex items-center px-1 text-gray-500 hover:text-white transition-colors"
            aria-label="Limpiar búsqueda"
          >
            <svg class="h-4 w-4" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd"/>
            </svg>
          </button>
        }

        <!-- Inline loading spinner (right side of input) -->
        @if (isLoading()) {
          <span
            class="absolute inset-y-0 right-4 flex items-center"
            aria-label="Buscando…"
          >
            <svg
              class="h-4 w-4 animate-spin text-[#e50914]"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
              aria-hidden="true"
            >
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              />
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8v8H4z"
              />
            </svg>
          </span>
        }
      </div>

      <!-- Error message -->
      @if (error()) {
        <p
          role="alert"
          class="mt-2 text-sm text-red-400"
        >
          {{ error() }}
        </p>
      }

      <!-- Results dropdown -->
      @if (results().length > 0) {
        <ul
          role="listbox"
          aria-label="Resultados de búsqueda"
          class="absolute z-50 mt-2 w-full overflow-hidden rounded-xl border border-white/10
                 bg-[#1a1a2e] shadow-2xl shadow-black/50 backdrop-blur-md"
        >
          @for (item of results(); track item.id_imdb) {
            <li role="option">
              <button
                type="button"
                (click)="onSelectResult(item)"
                class="flex w-full items-center gap-3 px-4 py-3 text-left
                       transition-colors duration-150 hover:bg-white/5 focus:bg-white/5
                       focus:outline-none border-b border-white/5 last:border-0"
              >
                <!-- Poster thumbnail -->
                @if (item.poster_url) {
                  <img
                    [src]="item.poster_url"
                    [alt]="item.titulo"
                    class="h-14 w-10 flex-shrink-0 rounded-md object-cover shadow-sm"
                    loading="lazy"
                  />
                } @else {
                  <div
                    class="flex h-14 w-10 flex-shrink-0 items-center justify-center
                           rounded-md bg-white/10 text-gray-500"
                    aria-hidden="true"
                  >
                    <svg
                      class="h-5 w-5"
                      xmlns="http://www.w3.org/2000/svg"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="1.5"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M15.75 10.5l4.72-4.72a.75.75 0 011.28.53v11.38a.75.75 0 01-1.28.53l-4.72-4.72M4.5 18.75h9a2.25 2.25 0 002.25-2.25v-9A2.25 2.25 0 0013.5 5.25h-9A2.25 2.25 0 002.25 7.5v9A2.25 2.25 0 004.5 18.75z"
                      />
                    </svg>
                  </div>
                }

                <!-- Title + type badge -->
                <div class="min-w-0 flex-1">
                  <p class="truncate text-sm font-medium text-white">
                    {{ item.titulo }}
                  </p>
                  <span
                    class="mt-0.5 inline-block rounded-full px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider"
                    [class]="item.tipo === 'movie'
                      ? 'bg-blue-500/20 text-blue-300'
                      : 'bg-purple-500/20 text-purple-300'"
                  >
                    {{ item.tipo === 'movie' ? 'Película' : 'Serie' }}
                  </span>
                </div>

                <!-- Add icon -->
                <div class="flex-shrink-0 w-8 h-8 rounded-full bg-[#e50914]/10 flex items-center justify-center">
                  <svg
                    class="h-4 w-4 text-[#e50914]"
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2.5"
                    aria-hidden="true"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M12 4.5v15m7.5-7.5h-15"
                    />
                  </svg>
                </div>
              </button>
            </li>
          }
        </ul>
      }
    </div>
  `,
})
export class SearchBarComponent {
  // -------------------------------------------------------------------------
  // Dependencies
  // -------------------------------------------------------------------------
  private readonly mediaService = inject(MediaService);
  private readonly destroyRef = inject(DestroyRef);

  // -------------------------------------------------------------------------
  // Outputs
  // -------------------------------------------------------------------------
  /** Emitted when the user clicks a search result. The parent should call
   *  mediaService.create() with the selected SearchResult. */
  @Output() addItem = new EventEmitter<SearchResult>();

  // -------------------------------------------------------------------------
  // State
  // -------------------------------------------------------------------------
  readonly searchControl = new FormControl<string>('', { nonNullable: true });
  readonly results = signal<SearchResult[]>([]);
  readonly isLoading = signal(false);
  readonly error = signal<string | null>(null);

  // -------------------------------------------------------------------------
  // RxJS pipeline — set up in constructor so takeUntilDestroyed works
  // -------------------------------------------------------------------------
  constructor() {
    this.searchControl.valueChanges
      .pipe(
        debounceTime(400),
        distinctUntilChanged(),
        tap(query => {
          if (!query || query.length < 2) {
            this.results.set([]);
            this.error.set(null);
            this.isLoading.set(false);
          }
        }),
        filter(query => !!query && query.length >= 2),
        tap(() => this.isLoading.set(true)),
        switchMap(query =>
          this.mediaService.search(query).pipe(
            catchError(err => {
              this.error.set(err.message ?? 'Error en la búsqueda');
              return of([]);
            }),
          ),
        ),
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe(results => {
        this.results.set(results);
        this.isLoading.set(false);
      });
  }

  // -------------------------------------------------------------------------
  // Event handlers
  // -------------------------------------------------------------------------
  onSelectResult(item: SearchResult): void {
    this.addItem.emit(item);
    // Clear the search after selection
    this.searchControl.setValue('');
    this.results.set([]);
  }
}
