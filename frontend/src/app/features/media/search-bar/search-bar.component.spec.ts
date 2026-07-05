import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting, HttpTestingController } from '@angular/common/http/testing';
import { By } from '@angular/platform-browser';

import { SearchBarComponent } from './search-bar.component';
import { SearchResult } from '../../../shared/models/media-item.model';

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

const makeResult = (id: string, titulo: string): SearchResult => ({
  id_imdb: id,
  titulo,
  tipo: 'movie',
  poster_url: null,
});

// ---------------------------------------------------------------------------
// Suite
// ---------------------------------------------------------------------------

describe('SearchBarComponent', () => {
  let fixture: ComponentFixture<SearchBarComponent>;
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

    fixture = TestBed.createComponent(SearchBarComponent);
    component = fixture.componentInstance;
    httpMock = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    jest.useRealTimers();
    httpMock.verify();
  });

  // -------------------------------------------------------------------------
  // Basic creation
  // -------------------------------------------------------------------------

  it('should create the component', () => {
    expect(component).toBeTruthy();
  });

  it('should render the search input', () => {
    const input = fixture.debugElement.query(By.css('input[type="search"]'));
    expect(input).toBeTruthy();
  });

  // -------------------------------------------------------------------------
  // Requirement 5.1 — debounce: query < 2 chars does NOT trigger a request
  // -------------------------------------------------------------------------

  it('should NOT send a request when query is 1 character (debounce + filter)', () => {
    component.searchControl.setValue('a');
    jest.advanceTimersByTime(500); // well past the 400ms debounce
    httpMock.expectNone('/search');
  });

  it('should NOT send a request when query is empty', () => {
    component.searchControl.setValue('');
    jest.advanceTimersByTime(500);
    httpMock.expectNone('/search');
  });

  it('should send a request after 400ms debounce when query is >= 2 chars', () => {
    component.searchControl.setValue('ab');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search' && r.params.get('q') === 'ab');
    req.flush([]);
  });

  it('should NOT send a request before 400ms have elapsed', () => {
    component.searchControl.setValue('ab');
    jest.advanceTimersByTime(300); // not yet
    httpMock.expectNone('/search');
    jest.advanceTimersByTime(100); // now it fires
    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([]);
  });

  // -------------------------------------------------------------------------
  // Requirement 5.2 — distinctUntilChanged: same value does not re-trigger
  // -------------------------------------------------------------------------

  it('should NOT send a second request when the same query is typed again', () => {
    component.searchControl.setValue('ab');
    jest.advanceTimersByTime(400);
    const req1 = httpMock.expectOne(r => r.url === '/search');
    req1.flush([]);

    // Same value again — distinctUntilChanged should suppress it
    component.searchControl.setValue('ab');
    jest.advanceTimersByTime(400);
    httpMock.expectNone('/search');
  });

  // -------------------------------------------------------------------------
  // Requirement 5.3 — clearing the input cancels pending request and clears results
  // -------------------------------------------------------------------------

  it('should clear results when input is cleared', () => {
    // First get some results
    component.searchControl.setValue('matrix');
    jest.advanceTimersByTime(400);
    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([makeResult('tt0133093', 'The Matrix')]);
    fixture.detectChanges();

    expect(component.results().length).toBe(1);

    // Now clear the input
    component.searchControl.setValue('');
    jest.advanceTimersByTime(400);
    fixture.detectChanges();

    expect(component.results().length).toBe(0);
    httpMock.expectNone('/search');
  });

  it('should clear error when input is cleared', () => {
    // Trigger an error first
    component.searchControl.setValue('fail');
    jest.advanceTimersByTime(400);
    const req = httpMock.expectOne(r => r.url === '/search');
    req.error(new ProgressEvent('error'));
    fixture.detectChanges();

    expect(component.error()).not.toBeNull();

    // Clear the input
    component.searchControl.setValue('');
    jest.advanceTimersByTime(400);
    fixture.detectChanges();

    expect(component.error()).toBeNull();
  });

  it('should clear results when query drops below 2 chars', () => {
    component.searchControl.setValue('ab');
    jest.advanceTimersByTime(400);
    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([makeResult('tt1', 'Test')]);
    fixture.detectChanges();

    expect(component.results().length).toBe(1);

    component.searchControl.setValue('a'); // back to 1 char
    jest.advanceTimersByTime(400);
    fixture.detectChanges();

    expect(component.results().length).toBe(0);
    httpMock.expectNone('/search');
  });

  // -------------------------------------------------------------------------
  // Requirement 5.4 — loading indicator shown during search
  // -------------------------------------------------------------------------

  it('should set isLoading to true while request is in flight', () => {
    component.searchControl.setValue('batman');
    jest.advanceTimersByTime(400);

    // After debounce fires, isLoading should be true before response arrives
    expect(component.isLoading()).toBe(true);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([]);
    fixture.detectChanges();

    expect(component.isLoading()).toBe(false);
  });

  it('should render the loading spinner in the DOM while isLoading is true', () => {
    component.searchControl.setValue('batman');
    jest.advanceTimersByTime(400);
    fixture.detectChanges();

    const spinner = fixture.debugElement.query(By.css('[aria-label="Buscando…"]'));
    expect(spinner).toBeTruthy();

    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([]);
    fixture.detectChanges();

    const spinnerAfter = fixture.debugElement.query(By.css('[aria-label="Buscando…"]'));
    expect(spinnerAfter).toBeNull();
  });

  // -------------------------------------------------------------------------
  // Requirement 5.5 — error message shown on search failure
  // -------------------------------------------------------------------------

  it('should display an error message when the search request fails', () => {
    component.searchControl.setValue('fail');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.error(new ProgressEvent('error'));
    fixture.detectChanges();

    expect(component.error()).not.toBeNull();

    const errorEl = fixture.debugElement.query(By.css('[role="alert"]'));
    expect(errorEl).toBeTruthy();
  });

  it('should set isLoading to false after an error', () => {
    component.searchControl.setValue('fail');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.error(new ProgressEvent('error'));
    fixture.detectChanges();

    expect(component.isLoading()).toBe(false);
  });

  // -------------------------------------------------------------------------
  // Results displayed when search returns data
  // -------------------------------------------------------------------------

  it('should display results when search returns data', () => {
    const mockResults: SearchResult[] = [
      makeResult('tt0133093', 'The Matrix'),
      makeResult('tt0234215', 'The Matrix Reloaded'),
    ];

    component.searchControl.setValue('matrix');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush(mockResults);
    fixture.detectChanges();

    expect(component.results().length).toBe(2);

    const listItems = fixture.debugElement.queryAll(By.css('[role="option"]'));
    expect(listItems.length).toBe(2);
  });

  it('should show the result title in the dropdown', () => {
    component.searchControl.setValue('matrix');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([makeResult('tt0133093', 'The Matrix')]);
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.textContent).toContain('The Matrix');
  });

  // -------------------------------------------------------------------------
  // (addItem) event emitted when result is clicked
  // -------------------------------------------------------------------------

  it('should emit addItem event when a result is clicked', () => {
    const mockResult = makeResult('tt0133093', 'The Matrix');

    component.searchControl.setValue('matrix');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([mockResult]);
    fixture.detectChanges();

    const emittedItems: SearchResult[] = [];
    component.addItem.subscribe((item: SearchResult) => emittedItems.push(item));

    const button = fixture.debugElement.query(By.css('[role="option"] button'));
    button.nativeElement.click();
    fixture.detectChanges();

    expect(emittedItems.length).toBe(1);
    expect(emittedItems[0]).toEqual(mockResult);
  });

  it('should clear results and search input after a result is clicked', () => {
    component.searchControl.setValue('matrix');
    jest.advanceTimersByTime(400);

    const req = httpMock.expectOne(r => r.url === '/search');
    req.flush([makeResult('tt0133093', 'The Matrix')]);
    fixture.detectChanges();

    const button = fixture.debugElement.query(By.css('[role="option"] button'));
    button.nativeElement.click();
    jest.advanceTimersByTime(400); // let debounce settle after setValue('')
    fixture.detectChanges();

    expect(component.results().length).toBe(0);
    expect(component.searchControl.value).toBe('');
    httpMock.expectNone('/search');
  });

  // -------------------------------------------------------------------------
  // switchMap — only the latest request matters (cancellation)
  // -------------------------------------------------------------------------

  it('should only use the result of the latest request (switchMap)', () => {
    component.searchControl.setValue('ab');
    jest.advanceTimersByTime(400);
    // First request is in flight
    httpMock.expectOne(r => r.url === '/search' && r.params.get('q') === 'ab');

    // Type a new query before the first response arrives — switchMap cancels req1
    component.searchControl.setValue('abc');
    jest.advanceTimersByTime(400);
    const req2 = httpMock.expectOne(r => r.url === '/search' && r.params.get('q') === 'abc');

    // Only flush the second (active) request
    req2.flush([makeResult('tt2', 'New Result')]);
    fixture.detectChanges();

    expect(component.results().length).toBe(1);
    expect(component.results()[0].titulo).toBe('New Result');
  });
});
