// Feature: movies-series-manager, Property 18: El debounce garantiza como máximo una petición por ráfaga de teclas

/**
 * Property-Based Test — Property 18
 *
 * For any sequence of N strings (N ∈ [2, 20]) typed in rapid succession
 * (all within <400ms of each other), the SearchBar SHALL send exactly
 * 1 HTTP request to `/search`.
 *
 * **Validates: Requirements 5.1, 5.2**
 */

import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting, HttpTestingController } from '@angular/common/http/testing';
import * as fc from 'fast-check';

import { SearchBarComponent } from './search-bar.component';

describe('SearchBarComponent — PBT Property 18: debounce garantiza como máximo una petición por ráfaga', () => {
  let component: SearchBarComponent;
  let httpMock: HttpTestingController;

  beforeEach(async () => {
    jest.useFakeTimers();

    await TestBed.configureTestingModule({
      imports: [SearchBarComponent],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(SearchBarComponent);
    component = fixture.componentInstance;
    httpMock = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    // Flush any outstanding requests before verifying
    httpMock.match(() => true).forEach(req => req.flush([]));
    httpMock.verify();
    jest.useRealTimers();
  });

  it(
    'Property 18: for any burst of N strings typed within 400ms, exactly 1 HTTP request is sent',
    () => {
      // Generator: array of strings, each with at least 2 chars (to pass the filter)
      // and at most 20 chars, array length in [2, 20]
      const burstArb = fc.array(
        fc.string({ minLength: 2, maxLength: 20 }),
        { minLength: 2, maxLength: 20 },
      );

      fc.assert(
        fc.property(burstArb, (burst) => {
          // --- Reset state between iterations ---
          // Clear the control to '' first and advance timers so debounce settles
          component.searchControl.setValue('');
          jest.advanceTimersByTime(500);
          // Flush any residual requests from the reset
          httpMock.match(() => true).forEach(req => req.flush([]));

          // --- Type the burst: each keystroke within 50ms of the previous (< 400ms gap) ---
          for (const query of burst) {
            component.searchControl.setValue(query);
            jest.advanceTimersByTime(50); // < 400ms debounce — does not fire yet
          }

          // --- Advance past the debounce window so the final query fires ---
          jest.advanceTimersByTime(400);

          // --- Verify: exactly 1 HTTP request was made ---
          const requests = httpMock.match(r => r.url === '/search');
          const count = requests.length;

          // Flush all matched requests to keep HttpTestingController clean
          requests.forEach(req => req.flush([]));

          expect(count).toBe(1);
        }),
        { numRuns: 100 },
      );
    },
  );
});
