import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { MediaItem, SearchResult } from '../../shared/models/media-item.model';

// ---------------------------------------------------------------------------
// Request interfaces
// ---------------------------------------------------------------------------

export interface CreateMediaRequest {
  id_imdb: string;
  titulo: string;
  tipo: 'movie' | 'series';
  poster_url?: string | null;
}

export interface PatchMediaRequest {
  status?: 'pendiente' | 'visto';
  /** Rating value between 1 and 5 (inclusive). */
  rating?: number;
}

// ---------------------------------------------------------------------------
// Service
// ---------------------------------------------------------------------------

/**
 * MediaService handles all CRUD operations for MediaItems and the IMDb search
 * proxy. It uses relative URLs so that the Angular dev-proxy (or a reverse
 * proxy in production) forwards requests to the Go backend. The auth
 * interceptor is responsible for attaching the `Authorization: Bearer` header.
 *
 * Relative base paths:
 *   GET    /media          → list all items for the authenticated user
 *   POST   /media          → create a new item
 *   PATCH  /media/:id      → update status or rating
 *   DELETE /media/:id      → remove an item
 *   GET    /search?q=...   → proxy search to IMDb (OMDb)
 */
@Injectable({ providedIn: 'root' })
export class MediaService {
  private readonly http = inject(HttpClient);

  /**
   * Returns all MediaItems belonging to the authenticated user.
   * Corresponds to: GET /media
   * Validates: Requirements 4.4
   */
  getAll(): Observable<MediaItem[]> {
    return this.http.get<MediaItem[]>('/media');
  }

  /**
   * Creates a new MediaItem for the authenticated user.
   * The backend always initialises `status` to `"pendiente"` and `rating` to `null`.
   * Corresponds to: POST /media
   * Validates: Requirements 4.1
   */
  create(item: CreateMediaRequest): Observable<MediaItem> {
    return this.http.post<MediaItem>('/media', item);
  }

  /**
   * Partially updates an existing MediaItem (status and/or rating).
   * Corresponds to: PATCH /media/:id
   * Validates: Requirements 4.5, 4.7
   */
  patch(id: number, data: PatchMediaRequest): Observable<MediaItem> {
    return this.http.patch<MediaItem>(`/media/${id}`, data);
  }

  /**
   * Deletes a MediaItem by id.
   * Corresponds to: DELETE /media/:id
   * Validates: Requirements 4.9
   */
  delete(id: number): Observable<void> {
    return this.http.delete<void>(`/media/${id}`);
  }

  /**
   * Searches for movies/series via the backend IMDb proxy.
   * Corresponds to: GET /search?q=<query>
   * Validates: Requirements 3.1
   */
  search(query: string): Observable<SearchResult[]> {
    const params = new HttpParams().set('q', query);
    return this.http.get<SearchResult[]>('/search', { params });
  }
}
