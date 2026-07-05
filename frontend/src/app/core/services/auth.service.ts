import { Injectable, PLATFORM_ID, Signal, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';

const TOKEN_KEY = 'auth_token';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly platformId = inject(PLATFORM_ID);
  private readonly isBrowser = isPlatformBrowser(this.platformId);

  /** Signal that holds the current user derived from the stored JWT, or null if not authenticated. */
  readonly currentUser: Signal<{ email: string } | null>;

  private readonly _currentUser = signal<{ email: string } | null>(
    this._decodeUserFromToken(this.getToken())
  );

  constructor() {
    this.currentUser = this._currentUser.asReadonly();
  }

  /**
   * Registers a new user.
   * POST /register → { email }
   */
  register(email: string, password: string): Observable<{ email: string }> {
    return this.http.post<{ email: string }>('/register', { email, password });
  }

  /**
   * Logs in an existing user.
   * POST /login → { token }
   * Stores the JWT in localStorage and updates the currentUser signal.
   */
  login(email: string, password: string): Observable<{ token: string }> {
    return this.http.post<{ token: string }>('/login', { email, password }).pipe(
      tap(response => {
        if (this.isBrowser) {
          localStorage.setItem(TOKEN_KEY, response.token);
        }
        this._currentUser.set(this._decodeUserFromToken(response.token));
      })
    );
  }

  /**
   * Logs out the current user by removing the JWT from localStorage
   * and clearing the currentUser signal.
   */
  logout(): void {
    if (this.isBrowser) {
      localStorage.removeItem(TOKEN_KEY);
    }
    this._currentUser.set(null);
  }

  /**
   * Returns the stored JWT token, or null if not present.
   */
  getToken(): string | null {
    if (!this.isBrowser) {
      return null;
    }
    return localStorage.getItem(TOKEN_KEY);
  }

  /**
   * Returns true if a JWT token is currently stored.
   */
  isAuthenticated(): boolean {
    return this.getToken() !== null;
  }

  /**
   * Decodes the JWT payload (base64url middle segment) and extracts the email claim.
   * Returns null if the token is absent, malformed, or missing the email claim.
   */
  private _decodeUserFromToken(token: string | null): { email: string } | null {
    if (!token) {
      return null;
    }

    try {
      const parts = token.split('.');
      if (parts.length !== 3) {
        return null;
      }

      // Base64url → Base64 → decode
      const base64 = parts[1].replace(/-/g, '+').replace(/_/g, '/');
      const jsonPayload = decodeURIComponent(
        atob(base64)
          .split('')
          .map(c => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
          .join('')
      );

      const payload = JSON.parse(jsonPayload) as Record<string, unknown>;

      if (typeof payload['email'] !== 'string') {
        return null;
      }

      return { email: payload['email'] };
    } catch {
      return null;
    }
  }
}
