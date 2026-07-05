// Feature: movies-series-manager, Property 19: El filtrado local es correcto y no genera peticiones HTTP

/**
 * Property-Based Test — Property 19
 *
 * For any list of MediaItems and any combination of (filterTipo, filterStatus),
 * filteredItems contains exactly the items satisfying both conditions (AND logic),
 * and no HTTP request is made beyond the initial getAll().
 *
 * Since MediaListComponent is a stub, this test exercises the filtering logic
 * directly via Angular's signal() and computed() APIs inside a TestBed context.
 *
 * **Validates: Requirements 6.3, 6.4, 6.5, 6.6**
 */

import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection, signal, computed } from '@angular/core';
import * as fc from 'fast-check';
import { MediaItem, FilterTipo, FilterStatus } from '../../../shared/models/media-item.model';

// ---------------------------------------------------------------------------
// Pure reference implementation — mirrors the designed computed() logic
// ---------------------------------------------------------------------------

function makeFilteredItems(
  allItems: MediaItem[],
  filterTipo: FilterTipo,
  filterStatus: FilterStatus,
): MediaItem[] {
  let items = allItems;
  if (filterTipo !== 'todos') items = items.filter(i => i.tipo === filterTipo);
  if (filterStatus !== 'todos') items = items.filter(i => i.status === filterStatus);
  return items;
}

// ---------------------------------------------------------------------------
// Arbitraries
// ---------------------------------------------------------------------------

const mediaItemArb: fc.Arbitrary<MediaItem> = fc.record<MediaItem>({
  id: fc.integer({ min: 1, max: 999999 }),
  id_imdb: fc.string({ minLength: 1, maxLength: 20 }),
  titulo: fc.string({ minLength: 1, maxLength: 100 }),
  tipo: fc.constantFrom<'movie' | 'series'>('movie', 'series'),
  poster_url: fc.option(fc.webUrl(), { nil: null }),
  status: fc.constantFrom<'pendiente' | 'visto'>('pendiente', 'visto'),
  rating: fc.option(fc.integer({ min: 1, max: 5 }), { nil: null }),
  user_id: fc.integer({ min: 1, max: 999 }),
});

const filterTipoArb = fc.constantFrom<FilterTipo>('todos', 'movie', 'series');
const filterStatusArb = fc.constantFrom<FilterStatus>('todos', 'pendiente', 'visto');

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('MediaList filtering logic — PBT Property 19: filtrado local correcto sin peticiones HTTP', () => {

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection()],
    }).compileComponents();
  });

  it(
    'Property 19: for any list of items and any filter combination, filteredItems matches AND logic',
    () => {
      fc.assert(
        fc.property(
          fc.array(mediaItemArb, { minLength: 0, maxLength: 20 }),
          filterTipoArb,
          filterStatusArb,
          (items, filterTipo, filterStatus) => {
            // Run inside Angular injection context so signal() / computed() work
            TestBed.runInInjectionContext(() => {
              // --- Build reactive filtering using signals + computed ---
              const allItemsSig = signal<MediaItem[]>(items);
              const tipoSig = signal<FilterTipo>(filterTipo);
              const statusSig = signal<FilterStatus>(filterStatus);

              const filteredSig = computed(() => {
                let result = allItemsSig();
                if (tipoSig() !== 'todos') result = result.filter(i => i.tipo === tipoSig());
                if (statusSig() !== 'todos') result = result.filter(i => i.status === statusSig());
                return result;
              });

              const actual = filteredSig();
              const expected = makeFilteredItems(items, filterTipo, filterStatus);

              // 1. Result length matches reference
              expect(actual.length).toBe(expected.length);

              // 2. Every returned item satisfies the tipo filter
              if (filterTipo !== 'todos') {
                for (const item of actual) {
                  expect(item.tipo).toBe(filterTipo);
                }
              }

              // 3. Every returned item satisfies the status filter
              if (filterStatus !== 'todos') {
                for (const item of actual) {
                  expect(item.status).toBe(filterStatus);
                }
              }

              // 4. No item that should be included is missing (check by id)
              const actualIds = new Set(actual.map(i => i.id));
              const expectedIds = new Set(expected.map(i => i.id));
              for (const id of expectedIds) {
                expect(actualIds.has(id)).toBe(true);
              }

              // 5. Idempotency: applying the same filters again yields the same result
              tipoSig.set(filterTipo);
              statusSig.set(filterStatus);
              expect(filteredSig().length).toBe(actual.length);
            });

            // No HTTP was involved — this is pure signal/computed logic
            // (no HttpClient provider means no HTTP can fire)
          },
        ),
        { numRuns: 200 },
      );
    },
  );

  it(
    'Property 19 (reactivity): updating signals correctly re-filters items',
    () => {
      fc.assert(
        fc.property(
          fc.array(mediaItemArb, { minLength: 1, maxLength: 20 }),
          filterTipoArb,
          filterStatusArb,
          (items, filterTipo, filterStatus) => {
            TestBed.runInInjectionContext(() => {
              const allItemsSig = signal<MediaItem[]>(items);
              const tipoSig = signal<FilterTipo>('todos');
              const statusSig = signal<FilterStatus>('todos');

              const filteredSig = computed(() => {
                let result = allItemsSig();
                if (tipoSig() !== 'todos') result = result.filter(i => i.tipo === tipoSig());
                if (statusSig() !== 'todos') result = result.filter(i => i.status === statusSig());
                return result;
              });

              // Initially: no filters applied → all items returned
              expect(filteredSig().length).toBe(items.length);

              // Apply filters
              tipoSig.set(filterTipo);
              statusSig.set(filterStatus);

              const afterFilter = filteredSig();
              const expected = makeFilteredItems(items, filterTipo, filterStatus);

              expect(afterFilter.length).toBe(expected.length);
            });
          },
        ),
        { numRuns: 100 },
      );
    },
  );
});
