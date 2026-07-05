import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router } from '@angular/router';
import { MediaService } from '../../../core/services/media.service';
import { AuthService } from '../../../core/services/auth.service';
import { MediaItem, FilterTipo, FilterStatus } from '../../../shared/models/media-item.model';
import { SearchBarComponent } from '../search-bar/search-bar.component';
import { FilterPanelComponent } from '../filter-panel/filter-panel.component';
import { MediaCardComponent } from '../media-card/media-card.component';

/**
 * MediaListComponent — main feature component.
 *
 * Manages the user's media list using Angular Signals.
 * Filtering is done locally via computed() — no extra HTTP requests.
 *
 * Validates: Requirements 6.3, 6.4, 6.5, 6.6, 6.7, 7.4, 7.5
 */
@Component({
  selector: 'app-media-list',
  standalone: true,
  imports: [CommonModule, SearchBarComponent, FilterPanelComponent, MediaCardComponent],
  template: `
    <div class="relative min-h-screen bg-[#0a0a0a] text-white">
      <!-- Decorative background glow -->
      <div class="fixed inset-0 overflow-hidden pointer-events-none" aria-hidden="true">
        <div class="absolute -top-40 -right-40 w-96 h-96 bg-[#e50914]/5 rounded-full blur-3xl"></div>
        <div class="absolute bottom-0 left-1/4 w-80 h-80 bg-[#141414] rounded-full blur-3xl"></div>
      </div>

      <!-- Header / Navbar -->
      <header class="sticky top-0 z-40 bg-[#0a0a0a]/95 backdrop-blur-sm border-b border-white/5">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex items-center justify-between">
          <h1 class="text-2xl md:text-3xl font-bold tracking-tight">
            <span class="text-[#e50914]">TV</span><span class="text-white">Selector</span>
          </h1>
          <div class="flex items-center gap-3">
            <span class="hidden sm:inline-block text-sm text-gray-400">Mi colección</span>
            <button
              (click)="onLogout()"
              class="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-white/5 border border-white/10
                     text-sm text-gray-400 hover:text-white hover:bg-white/10 transition-all duration-200"
              title="Cerrar sesión"
            >
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
              </svg>
              <span class="hidden sm:inline">Salir</span>
            </button>
          </div>
        </div>
      </header>

      <!-- Main content -->
      <main class="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <!-- Search bar -->
        <div class="mb-8 max-w-2xl">
          <app-search-bar (addItem)="onAddItem($event)" />
        </div>

        <!-- Filter panel -->
        <div class="mb-8">
          <app-filter-panel
            (filterTipoChange)="filterTipo.set($event)"
            (filterStatusChange)="filterStatus.set($event)"
          />
        </div>

        <!-- Empty state -->
        @if (filteredItems().length === 0) {
          <div class="flex flex-col items-center justify-center py-24 text-center">
            <svg class="w-16 h-16 text-gray-600 mb-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1">
              <path stroke-linecap="round" stroke-linejoin="round" d="M7 4v16M17 4v16M3 8h4m10 0h4M3 12h18M3 16h4m10 0h4M4 20h16a1 1 0 001-1V5a1 1 0 00-1-1H4a1 1 0 00-1 1v14a1 1 0 001 1z" />
            </svg>
            <p class="text-gray-400 text-lg font-medium">No hay items que coincidan con los filtros</p>
            <p class="text-gray-600 text-sm mt-1">Intenta buscar algo o cambia los filtros</p>
          </div>
        }

        <!-- Media grid — responsive columns per Requirements 7.4, 7.5 -->
        @if (filteredItems().length > 0) {
          <div class="grid gap-5
                      grid-cols-2
                      sm:grid-cols-3 md:grid-cols-4
                      xl:grid-cols-5 2xl:grid-cols-6">
            @for (item of filteredItems(); track item.id) {
              <app-media-card
                [item]="item"
                (statusChange)="onStatusChange(item, $event)"
                (ratingChange)="onRatingChange(item, $event)"
                (deleteItem)="onDelete(item)"
              />
            }
          </div>
        }
      </main>
    </div>
  `,
})
export class MediaListComponent implements OnInit {
  private readonly mediaService = inject(MediaService);
  private readonly authService = inject(AuthService);
  private readonly router = inject(Router);

  // ---------------------------------------------------------------------------
  // Base state
  // ---------------------------------------------------------------------------
  readonly allItems = signal<MediaItem[]>([]);
  readonly filterTipo = signal<FilterTipo>('todos');
  readonly filterStatus = signal<FilterStatus>('todos');

  // ---------------------------------------------------------------------------
  // Derived — no HTTP request triggered (Requirements 6.3)
  // ---------------------------------------------------------------------------
  readonly filteredItems = computed(() => {
    let items = this.allItems();
    if (this.filterTipo() !== 'todos') {
      items = items.filter(i => i.tipo === this.filterTipo());
    }
    if (this.filterStatus() !== 'todos') {
      items = items.filter(i => i.status === this.filterStatus());
    }
    return items;
  });

  // ---------------------------------------------------------------------------
  // Lifecycle
  // ---------------------------------------------------------------------------
  ngOnInit(): void {
    this.mediaService.getAll().subscribe({
      next: items => this.allItems.set(items),
    });
  }

  // ---------------------------------------------------------------------------
  // Event handlers
  // ---------------------------------------------------------------------------
  onAddItem(result: import('../../../shared/models/media-item.model').SearchResult): void {
    this.mediaService
      .create({
        id_imdb: result.id_imdb,
        titulo: result.titulo,
        tipo: result.tipo,
        poster_url: result.poster_url,
      })
      .subscribe({
        next: newItem => this.allItems.update(items => [...items, newItem]),
        error: (err: unknown) => {
          if (err && typeof err === 'object' && 'status' in err && (err as {status: number}).status === 409) {
            // Item already in list — ignore silently (it's already displayed)
          }
        },
      });
  }

  onStatusChange(item: MediaItem, newStatus: 'pendiente' | 'visto'): void {
    this.mediaService.patch(item.id, { status: newStatus }).subscribe({
      next: updated =>
        this.allItems.update(items => items.map(i => (i.id === updated.id ? updated : i))),
    });
  }

  onRatingChange(item: MediaItem, newRating: number): void {
    this.mediaService.patch(item.id, { rating: newRating }).subscribe({
      next: updated =>
        this.allItems.update(items => items.map(i => (i.id === updated.id ? updated : i))),
    });
  }

  onDelete(item: MediaItem): void {
    this.mediaService.delete(item.id).subscribe({
      next: () => this.allItems.update(items => items.filter(i => i.id !== item.id)),
    });
  }

  onLogout(): void {
    this.authService.logout();
    this.router.navigate(['/login']);
  }
}
