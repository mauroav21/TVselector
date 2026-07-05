// Feature: movies-series-manager, Property 19: El filtrado local es correcto y no genera peticiones HTTP

/**
 * Property-based tests for MediaListComponent — Property 19
 *
 * Property 19: For any list of MediaItems in memory and any combination of
 * filters (filterTipo, filterStatus), the computed filteredItems SHALL contain
 * exactly the items satisfying both conditions simultaneously (AND logic), and
 * SHALL NOT trigger an additional HTTP request.
 *
 * Validates: Requirements 6.3, 6.4, 6.5, 6.6
 *
 * Testing approach:
 *   - Instantiate MediaListComponent in TestBed with a mocked MediaService
 *     whose getAll() returns a controlled list.
 *   - Set allItems signal directly to the generated list.
 *   - Apply filter combinations and verify filteredItems() via computed().
 *   - Verify getAll() is called exactly once (at ngOnInit) — not on filter changes.
 */

import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import * as fc from 'fast-check';
import { of } from 'rxjs';
import { MediaListComponent } from './media-list.component';
import { MediaService } from '../../../core/services/media.service';
import { MediaItem, FilterTipo, FilterStatus } from '../../../shared/models/media-item.model';

// ---------------------------------------------------------------------------
// Arbitraries
// ---------------------------------------------------------------------------

const tipoArb = fc.constantFrom<'movie' | 'series'>('movie', 'series');
const statusArb = fc.constantFrom<'pendiente' | 'visto'>('pendiente', 'visto');

const mediaItemArb = fc
  .record<MediaItem>({
    id: fc.integer({ min: 1, max: 100_000 }),
    id_imdb: fc.string({ minLength: 2, maxLength: 20 }).filter(s => s.trim().length > 0),
    titulo: fc.string({ minLength: 1, maxLength: 100 }),
    tipo: tipoArb,
    poster_url: fc.option(fc.webUrl(), { nil: null }),
    status: statusArb,
    rating: fc.option(fc.integer({ min: 1, max: 5 }), { nil: null }),
    user_id: fc.integer({ min: 1, max: 1000 }),
  });

/**
 * Generates a list of MediaItems with unique IDs to avoid Angular NG0955
 * "duplicate track keys" warnings when the list is rendered in the template.
 */
const mediaItemListArb = fc
  .array(mediaItemArb, { minLength: 0, maxLength: 30 })
  .map(items => {
    // Assign sequential IDs so they are always unique within a generated list
    return items.map((item, idx) => ({ ...item, id: idx + 1 }));
  });

const filterTipoArb = fc.constantFrom<FilterTipo>('todos', 'movie', 'series');
const filterStatusArb = fc.constantFrom<FilterStatus>('todos', 'pendiente', 'visto');

// ---------------------------------------------------------------------------
// Helper: reference implementation of the expected filter logic
// ---------------------------------------------------------------------------
function expectedFilter(
  items: MediaItem[],
  filterTipo: FilterTipo,
  filterStatus: FilterStatus,
): MediaItem[] {
  let result = items;
  if (filterTipo !== 'todos') {
    result = result.filter(i => i.tipo === filterTipo);
  }
  if (filterStatus !== 'todos') {
    result = result.filter(i => i.status === filterStatus);
  }
  return result;
}

// ---------------------------------------------------------------------------
// Suite
// ---------------------------------------------------------------------------

describe('MediaListComponent — Property 19: local filtering is correct and generates no extra HTTP requests', () => {
  let getAllMock: jest.Mock;

  function buildTestBed(initialItems: MediaItem[]) {
    getAllMock = jest.fn().mockReturnValue(of(initialItems));

    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      imports: [MediaListComponent],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        {
          provide: MediaService,
          useValue: {
            getAll: getAllMock,
            search: jest.fn().mockReturnValue(of([])),
            create: jest.fn().mockReturnValue(of({})),
            patch: jest.fn().mockReturnValue(of({})),
            delete: jest.fn().mockReturnValue(of(undefined)),
          } satisfies Partial<MediaService>,
        },
      ],
    });
  }

  it('filteredItems matches AND logic for all filter combinations (≥100 iterations)', () => {
    fc.assert(
      fc.property(mediaItemListArb, filterTipoArb, filterStatusArb, (items, tipo, status) => {
        // Build a fresh TestBed for each run
        buildTestBed(items);
        const fixture = TestBed.createComponent(MediaListComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges(); // triggers ngOnInit → getAll()

        // --- Apply filters via signal setters ---
        component.filterTipo.set(tipo);
        component.filterStatus.set(status);
        // No need for detectChanges here — computed() is synchronous

        // --- Verify computed result ---
        const actual = component.filteredItems();
        const expected = expectedFilter(items, tipo, status);

        // Same length
        expect(actual.length).toBe(expected.length);

        // Same items (order-insensitive comparison by id)
        const actualIds = actual.map(i => i.id).sort();
        const expectedIds = expected.map(i => i.id).sort();
        expect(actualIds).toEqual(expectedIds);

        // --- Verify no additional HTTP calls ---
        // getAll should have been called exactly once (at ngOnInit)
        expect(getAllMock).toHaveBeenCalledTimes(1);
      }),
      { numRuns: 100, seed: 42 },
    );
  });

  it('shows all items when both filters are "todos"', () => {
    fc.assert(
      fc.property(mediaItemListArb, items => {
        buildTestBed(items);
        const fixture = TestBed.createComponent(MediaListComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();

        component.filterTipo.set('todos');
        component.filterStatus.set('todos');

        expect(component.filteredItems().length).toBe(items.length);
      }),
      { numRuns: 100, seed: 42 },
    );
  });

  it('returns empty array when no items match both active filters', () => {
    // Items that are all movies + pendiente; filters set to series + visto → empty
    const allMoviesPendiente = fc.array(
      mediaItemArb.map((i, _idx) => ({ ...i, tipo: 'movie' as const, status: 'pendiente' as const })),
      { minLength: 1, maxLength: 20 },
    ).map(items => items.map((item, idx) => ({ ...item, id: idx + 1 })));

    fc.assert(
      fc.property(allMoviesPendiente, items => {
        buildTestBed(items);
        const fixture = TestBed.createComponent(MediaListComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();

        component.filterTipo.set('series');
        component.filterStatus.set('visto');

        expect(component.filteredItems().length).toBe(0);
      }),
      { numRuns: 50, seed: 42 },
    );
  });

  it('applies tipo-only filter correctly when status is "todos"', () => {
    fc.assert(
      fc.property(mediaItemListArb, tipoArb, (items, tipo) => {
        buildTestBed(items);
        const fixture = TestBed.createComponent(MediaListComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();

        component.filterTipo.set(tipo);
        component.filterStatus.set('todos');

        const filtered = component.filteredItems();
        expect(filtered.every(i => i.tipo === tipo)).toBe(true);
        expect(filtered.length).toBe(items.filter(i => i.tipo === tipo).length);
      }),
      { numRuns: 100, seed: 42 },
    );
  });

  it('applies status-only filter correctly when tipo is "todos"', () => {
    fc.assert(
      fc.property(mediaItemListArb, statusArb, (items, status) => {
        buildTestBed(items);
        const fixture = TestBed.createComponent(MediaListComponent);
        const component = fixture.componentInstance;
        fixture.detectChanges();

        component.filterTipo.set('todos');
        component.filterStatus.set(status);

        const filtered = component.filteredItems();
        expect(filtered.every(i => i.status === status)).toBe(true);
        expect(filtered.length).toBe(items.filter(i => i.status === status).length);
      }),
      { numRuns: 100, seed: 42 },
    );
  });
});
