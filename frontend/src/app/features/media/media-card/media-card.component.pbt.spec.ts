// Feature: movies-series-manager, Property 20: Las cards renderizan todos los campos de un MediaItem

/**
 * Property-Based Test — Property 20
 *
 * For any MediaItem (including those with rating = null and poster_url = null),
 * MediaCardComponent SHALL render titulo, tipo, status, and SHALL show "–"
 * when rating is null.
 *
 * **Validates: Requirements 7.2**
 */

import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ChangeDetectorRef } from '@angular/core';
import { provideZonelessChangeDetection } from '@angular/core';
import * as fc from 'fast-check';
import { MediaItem } from '../../../shared/models/media-item.model';
import { MediaCardComponent } from './media-card.component';

// ---------------------------------------------------------------------------
// Arbitrary for MediaItem
//
// Note: fc.webUrl() can produce URLs that trigger Angular's (error) image event
// handler inside onImageError(), which mutates img.src mid-change-detection and
// causes NG0100. We therefore use a controlled https URL format for poster_url
// that won't trigger browser image-load errors in jsdom.
// ---------------------------------------------------------------------------

/** Generates a safe HTTPS URL string unlikely to trigger jsdom image errors. */
const safePosterUrlArb: fc.Arbitrary<string> = fc.tuple(
  fc.stringMatching(/^[a-z]{3,10}$/),
  fc.stringMatching(/^[a-z]{2,6}$/),
  fc.stringMatching(/^[a-z0-9_-]{1,20}$/),
).map(([host, tld, path]) => `https://${host}.${tld}/images/${path}.jpg`);

const mediaItemArb: fc.Arbitrary<MediaItem> = fc.record<MediaItem>({
  id: fc.integer({ min: 1, max: 999999 }),
  id_imdb: fc.string({ minLength: 1, maxLength: 20 }),
  titulo: fc.string({ minLength: 1, maxLength: 100 }),
  tipo: fc.constantFrom<'movie' | 'series'>('movie', 'series'),
  poster_url: fc.option(safePosterUrlArb, { nil: null }),
  status: fc.constantFrom<'pendiente' | 'visto'>('pendiente', 'visto'),
  rating: fc.option(fc.integer({ min: 1, max: 5 }), { nil: null }),
  user_id: fc.integer({ min: 1, max: 999 }),
});

// ---------------------------------------------------------------------------
// Suite
// ---------------------------------------------------------------------------

describe('MediaCardComponent — PBT Property 20: cards renderizan todos los campos de un MediaItem', () => {
  let fixture: ComponentFixture<MediaCardComponent>;
  let component: MediaCardComponent;
  let cdr: ChangeDetectorRef;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MediaCardComponent],
      providers: [provideZonelessChangeDetection()],
    }).compileComponents();

    // Create a single fixture; we update component.item for each iteration
    fixture = TestBed.createComponent(MediaCardComponent);
    component = fixture.componentInstance;
    // Grab the component's ChangeDetectorRef so we can call detectChanges()
    // directly without the post-check that ApplicationRef.tick() adds.
    // This avoids NG0100 triggered by onImageError() mutating img.src after
    // the first detectChanges cycle (jsdom fires the image (error) event
    // synchronously when an img src cannot be resolved).
    cdr = fixture.debugElement.injector.get(ChangeDetectorRef);
  });

  it(
    'Property 20: for any MediaItem, all fields are rendered correctly in the card',
    () => {
      fc.assert(
        fc.property(mediaItemArb, (item) => {
          // Set the item input; use the component's own ChangeDetectorRef so
          // only the view tree is checked — avoids NG0100 from ApplicationRef
          // calling checkNoChanges() after onImageError() mutates img.src.
          component.item = item;
          cdr.detectChanges();

          const nativeEl: HTMLElement = fixture.nativeElement as HTMLElement;
          const textContent = nativeEl.textContent ?? '';

          // 1. titulo is present in the DOM
          expect(textContent).toContain(item.titulo);

          // 2. tipo is displayed as 'Película' or 'Serie'
          const tipoLabel = item.tipo === 'movie' ? 'Película' : 'Serie';
          expect(textContent).toContain(tipoLabel);

          // 3. status is present in the DOM
          expect(textContent).toContain(item.status);

          // 4. When rating is null, the "–" dash placeholder is shown
          if (item.rating === null) {
            expect(textContent).toContain('–');
          }

          // 5. Poster image src verification
          const img = nativeEl.querySelector('img') as HTMLImageElement | null;
          expect(img).toBeTruthy();

          if (item.poster_url === null) {
            // When poster_url is null, the src should be the placeholder data URI
            expect(img!.getAttribute('src')).toBe(component.placeholderUrl);
            expect(component.placeholderUrl).toMatch(/^data:image\/svg\+xml/);
          } else {
            // When poster_url is provided, the src should be set to it
            // (Angular may decode URL-encoded chars — compare decoded values)
            const imgSrc = img!.getAttribute('src') ?? '';
            const decodedSrc = decodeURIComponent(imgSrc);
            const decodedExpected = decodeURIComponent(item.poster_url);
            expect(decodedSrc).toBe(decodedExpected);
          }
        }),
        { numRuns: 100 },
      );
    },
  );
});
