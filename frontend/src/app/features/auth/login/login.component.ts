import { Component, inject, signal } from '@angular/core';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { AuthService } from '../../../core/services/auth.service';

/**
 * Login component — Requirements 1.4, 7.1
 *
 * Standalone component with a reactive form for email/password login.
 * On success navigates to /media; on failure shows an inline error message.
 */
@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <div class="min-h-screen flex items-center justify-center bg-[#0a0a0a] px-4">
      <!-- Decorative background glow -->
      <div class="fixed inset-0 overflow-hidden pointer-events-none" aria-hidden="true">
        <div class="absolute -top-40 -right-40 w-96 h-96 bg-[#e50914]/5 rounded-full blur-3xl"></div>
        <div class="absolute -bottom-40 -left-40 w-96 h-96 bg-[#e50914]/3 rounded-full blur-3xl"></div>
        <div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[600px] h-[600px] bg-[#141414] rounded-full blur-3xl"></div>
      </div>

      <div class="relative w-full max-w-md">
        <!-- Card -->
        <div class="rounded-2xl bg-[#1a1a2e]/80 backdrop-blur-xl border border-white/5 p-8 sm:p-10 shadow-2xl shadow-black/60">

          <!-- Logo -->
          <div class="text-center mb-10">
            <h1 class="text-4xl font-black tracking-tight">
              <span class="text-[#e50914]">TV</span><span class="text-white">Selector</span>
            </h1>
            <p class="text-gray-500 text-sm mt-2">Inicia sesión para ver tu colección</p>
          </div>

          <!-- Error -->
          @if (errorMessage()) {
            <div role="alert" class="mb-6 flex items-center gap-3 rounded-xl bg-red-500/10 border border-red-500/20 px-4 py-3">
              <svg class="w-5 h-5 text-red-400 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <p class="text-sm text-red-300">{{ errorMessage() }}</p>
            </div>
          }

          <form [formGroup]="loginForm" (ngSubmit)="onSubmit()" novalidate class="space-y-5">

            <!-- Email -->
            <div>
              <label for="email" class="block text-sm font-medium text-gray-300 mb-1.5">
                Correo electrónico
              </label>
              <input
                id="email"
                type="email"
                formControlName="email"
                autocomplete="email"
                placeholder="tu&#64;email.com"
                class="w-full rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-white text-sm
                       placeholder-gray-600 focus:border-[#e50914] focus:outline-none focus:ring-2 focus:ring-[#e50914]/30
                       transition-all duration-200"
                [class.border-red-500]="emailControl.invalid && emailControl.touched"
                [class.focus:ring-red-500/30]="emailControl.invalid && emailControl.touched"
              />
              @if (emailControl.touched && emailControl.hasError('required')) {
                <p class="mt-1.5 text-xs text-red-400">El email es requerido</p>
              } @else if (emailControl.touched && emailControl.hasError('email')) {
                <p class="mt-1.5 text-xs text-red-400">Email inválido</p>
              }
            </div>

            <!-- Password -->
            <div>
              <label for="password" class="block text-sm font-medium text-gray-300 mb-1.5">
                Contraseña
              </label>
              <input
                id="password"
                type="password"
                formControlName="password"
                autocomplete="current-password"
                placeholder="••••••••"
                class="w-full rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-white text-sm
                       placeholder-gray-600 focus:border-[#e50914] focus:outline-none focus:ring-2 focus:ring-[#e50914]/30
                       transition-all duration-200"
                [class.border-red-500]="passwordControl.invalid && passwordControl.touched"
              />
              @if (passwordControl.touched && passwordControl.hasError('required')) {
                <p class="mt-1.5 text-xs text-red-400">Contraseña requerida</p>
              }
            </div>

            <!-- Submit -->
            <button
              type="submit"
              [disabled]="isLoading()"
              class="w-full rounded-xl bg-[#e50914] px-4 py-3.5 font-bold text-white text-sm uppercase tracking-wide
                     shadow-lg shadow-[#e50914]/20 hover:shadow-[#e50914]/40 hover:bg-[#f40612]
                     transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-[#e50914] focus:ring-offset-2 focus:ring-offset-[#1a1a2e]
                     disabled:cursor-not-allowed disabled:opacity-50 disabled:shadow-none"
            >
              @if (isLoading()) {
                <span class="inline-flex items-center gap-2">
                  <svg class="h-4 w-4 animate-spin" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z" />
                  </svg>
                  Iniciando sesión…
                </span>
              } @else {
                Iniciar sesión
              }
            </button>

          </form>

          <!-- Register link -->
          <p class="mt-8 text-center text-sm text-gray-500">
            ¿No tienes cuenta?
            <a routerLink="/register" class="font-semibold text-[#e50914] hover:text-[#f40612] transition-colors">
              Regístrate
            </a>
          </p>
        </div>
      </div>
    </div>
  `,
})
export class LoginComponent {
  private readonly authService = inject(AuthService);
  private readonly router = inject(Router);
  private readonly fb = inject(FormBuilder);

  readonly isLoading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  readonly loginForm = this.fb.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required]],
  });

  get emailControl() {
    return this.loginForm.controls['email'];
  }

  get passwordControl() {
    return this.loginForm.controls['password'];
  }

  onSubmit(): void {
    if (this.loginForm.invalid) {
      this.loginForm.markAllAsTouched();
      return;
    }

    this.isLoading.set(true);
    this.errorMessage.set(null);

    const { email, password } = this.loginForm.getRawValue();

    this.authService.login(email!, password!).subscribe({
      next: () => {
        this.isLoading.set(false);
        this.router.navigate(['/media']);
      },
      error: () => {
        this.isLoading.set(false);
        this.errorMessage.set('Credenciales inválidas. Por favor, verifica tu email y contraseña.');
      },
    });
  }
}
