// Feature: movies-series-manager, Property 18: El debounce garantiza como máximo una petición por ráfaga de teclas

/**
 * Property-based tests for SearchBarComponent — Property 18
 *
 * Property 18: For any burst of N keystrokes all occurring within a 400ms
 * window, the SearchBar SHALL send exactly 1 HTTP request to /search (not N).
 *
 * Validates: Requirements 5.1, 5.2
 *
 * Testing approach:
 *   - Uses jest.useFakeTimers() because the app uses zoneless change detection
 *     (setupZonelessTestEnv) and fakeAsync/tick is zone-based.
 *   - MediaService.search is mocked with jest.fn() returning NEVER (Observable
 *     that never emits) so we can count call count without worrying about
 *     asynchronous emissions affecting signal state.
 *   - fast-check generates sequences of N valid query strings (N ∈ [2, 20])
 *     representing keystrokes that all happen within < 400ms of each other.
 *   - After the burst we advance fake timers by 500ms to flush the debounce
 *     and assert exactly 1 call was made.
 */

import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import * as fc from 'fast-check';
import { NEVER, of } from 'rxjs';
import { SearchBarComponent } from './search-bar.component';
import { MediaService } from '../../../core/services/media.service';

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/** Minimum query length that triggers a search (defined in component). */
const MIN_QUERY_LEN = 2;

/** Arbitraries */
const validQueryArb = fc
  .string({ minLength: MIN_QUERY_LEN, maxLength: 50 })
  .filter(s => s.trim().length >= MIN_QUERY_LEN);

const burstArb = fc
  .array(validQueryArb, { minLength: 2, maxLength: 20 })
  // ensure all values in the burst are distinct so distinctUntilChanged
  // doesn't collapse them into fewer than expected events
  .filter(arr => new Set(arr).size === arr.length);

// ---------------------------------------------------------------------------
// Suite
// ---------------------------------------------------------------------------

describe('SearchBarComponent — Property 18: debounce limits requests to 1 per burst', () => {
  let fixture: ComponentFixture<SearchBarComponent>;
  let component: SearchBarComponent;
  let searchMock: jest.Mock;

  beforeEach(async () => {
    searchMock = jest.fn().mockReturnValue(NEVER);

    await TestBed.configureTestingModule({
      imports: [SearchBarComponent],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        {
          provide: MediaService,
          useValue: {
            search: searchMock,
            getAll: jest.fn().mockReturnValue(of([])),
            create: jest.fn().mockReturnValue(NEVER),
            patch: jest.fn().mockReturnValue(NEVER),
            delete: jest.fn().mockReturnValue(NEVER),
          } satisfies Partial<MediaService>,
        },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(SearchBarComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('sends exactly 1 search request per burst of keystrokes (≥100 iterations)', () => {
    // fc.assert runs the property at least `numRuns` times
    fc.assert(
      fc.property(burstArb, queries => {
        // -- Arrange --
        jest.useFakeTimers();
        searchMock.mockClear();
        // Reset the search control to empty so each run starts clean
        component.searchControl.setValue('', { emitEvent: false });

        // -- Act: simulate a burst of keystrokes with < 400ms between each --
        // We advance time by 100ms between each keystroke so the debounce
        // is never triggered mid-burst.
        for (const q of queries) {
          component.searchControl.setValue(q);
          jest.advanceTimersByTime(100);
        }

        // Now advance past the debounce window (400ms)
        jest.advanceTimersByTime(500);

        // -- Assert: exactly 1 call regardless of burst length --
        const callCount = searchMock.mock.calls.length;
        expect(callCount).toBe(1);

        // Cleanup timers for the next iteration
        jest.clearAllTimers();
        jest.useRealTimers();
      }),
      { numRuns: 100, seed: 42 },
    );
  });

  it('sends 0 requests when every value in the burst is < 2 characters', () => {
    fc.assert(
      fc.property(
        fc.array(fc.string({ minLength: 0, maxLength: 1 }), { minLength: 1, maxLength: 20 }),
        shortQueries => {
          jest.useFakeTimers();
          searchMock.mockClear();
          component.searchControl.setValue('', { emitEvent: false });

          for (const q of shortQueries) {
            component.searchControl.setValue(q);
            jest.advanceTimersByTime(100);
          }
          jest.advanceTimersByTime(500);

          expect(searchMock).not.toHaveBeenCalled();

          jest.clearAllTimers();
          jest.useRealTimers();
        },
      ),
      { numRuns: 50, seed: 42 },
    );
  });

  it('sends 0 requests when query is cleared mid-burst before debounce fires', () => {
    fc.assert(
      fc.property(validQueryArb, query => {
        jest.useFakeTimers();
        searchMock.mockClear();
        component.searchControl.setValue('', { emitEvent: false });

        // Type a valid query
        component.searchControl.setValue(query);
        jest.advanceTimersByTime(200); // < 400ms, debounce hasn't fired yet

        // Clear before debounce fires — clears results per Requirement 5.3
        component.searchControl.setValue('');
        jest.advanceTimersByTime(500); // flush

        // The final value is '' (length < 2), so the filter blocks it
        expect(searchMock).not.toHaveBeenCalled();

        jest.clearAllTimers();
        jest.useRealTimers();
      }),
      { numRuns: 100, seed: 42 },
    );
  });
});
