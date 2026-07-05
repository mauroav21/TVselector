import { Component, inject, signal } from '@angular/core';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { AuthService } from '../../../core/services/auth.service';

@Component({
  selector: 'app-register',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <div class="min-h-screen flex items-center justify-center bg-[#0a0a0a] px-4">
      <!-- Decorative background glow -->
      <div class="fixed inset-0 overflow-hidden pointer-events-none" aria-hidden="true">
        <div class="absolute -top-40 -left-40 w-96 h-96 bg-[#e50914]/5 rounded-full blur-3xl"></div>
        <div class="absolute -bottom-40 -right-40 w-96 h-96 bg-[#e50914]/3 rounded-full blur-3xl"></div>
        <div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[600px] h-[600px] bg-[#141414] rounded-full blur-3xl"></div>
      </div>

      <div class="relative w-full max-w-md">
        <div class="rounded-2xl bg-[#1a1a2e]/80 backdrop-blur-xl border border-white/5 p-8 sm:p-10 shadow-2xl shadow-black/60">

          <!-- Logo -->
          <div class="text-center mb-10">
            <h1 class="text-4xl font-black tracking-tight">
              <span class="text-[#e50914]">TV</span><span class="text-white">Selector</span>
            </h1>
            <p class="text-gray-500 text-sm mt-2">Crea tu cuenta para gestionar tu colección</p>
          </div>

          <!-- Server error -->
          @if (errorMessage()) {
            <div class="mb-6 flex items-center gap-3 rounded-xl bg-red-500/10 border border-red-500/20 px-4 py-3">
              <svg class="w-5 h-5 text-red-400 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <p class="text-sm text-red-300">{{ errorMessage() }}</p>
            </div>
          }

          <form [formGroup]="form" (ngSubmit)="onSubmit()" novalidate class="space-y-5">

            <!-- Email -->
            <div>
              <label for="email" class="block text-sm font-medium text-gray-300 mb-1.5">Email</label>
              <input
                id="email"
                type="email"
                formControlName="email"
                autocomplete="email"
                class="w-full rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-white text-sm
                       placeholder-gray-600 focus:border-[#e50914] focus:outline-none focus:ring-2 focus:ring-[#e50914]/30
                       transition-all duration-200"
                [class.border-red-500]="emailCtrl.invalid && emailCtrl.touched"
                placeholder="tu&#64;email.com"
              />
              @if (emailCtrl.touched && emailCtrl.hasError('required')) {
                <p class="text-red-400 text-xs mt-1.5">El email es obligatorio.</p>
              } @else if (emailCtrl.touched && emailCtrl.hasError('email')) {
                <p class="text-red-400 text-xs mt-1.5">Introduce un email válido.</p>
              }
            </div>

            <!-- Password -->
            <div>
              <label for="password" class="block text-sm font-medium text-gray-300 mb-1.5">Contraseña</label>
              <input
                id="password"
                type="password"
                formControlName="password"
                autocomplete="new-password"
                class="w-full rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-white text-sm
                       placeholder-gray-600 focus:border-[#e50914] focus:outline-none focus:ring-2 focus:ring-[#e50914]/30
                       transition-all duration-200"
                [class.border-red-500]="passwordCtrl.invalid && passwordCtrl.touched"
                placeholder="Mínimo 8 caracteres"
              />
              @if (passwordCtrl.touched && passwordCtrl.hasError('required')) {
                <p class="text-red-400 text-xs mt-1.5">La contraseña es obligatoria.</p>
              } @else if (passwordCtrl.touched && passwordCtrl.hasError('minlength')) {
                <p class="text-red-400 text-xs mt-1.5">La contraseña debe tener al menos 8 caracteres.</p>
              } @else if (passwordCtrl.touched && passwordCtrl.hasError('maxlength')) {
                <p class="text-red-400 text-xs mt-1.5">La contraseña no puede superar los 72 caracteres.</p>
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
                  Registrando…
                </span>
              } @else {
                Crear cuenta
              }
            </button>

          </form>

          <p class="text-gray-500 text-sm text-center mt-8">
            ¿Ya tienes cuenta?
            <a routerLink="/login" class="font-semibold text-[#e50914] hover:text-[#f40612] transition-colors">Inicia sesión</a>
          </p>
        </div>
      </div>
    </div>
  `,
})
export class RegisterComponent {
  private readonly authService = inject(AuthService);
  private readonly router = inject(Router);
  private readonly fb = inject(FormBuilder);

  readonly isLoading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  readonly form = this.fb.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(8), Validators.maxLength(72)]],
  });

  get emailCtrl() {
    return this.form.controls['email'];
  }

  get passwordCtrl() {
    return this.form.controls['password'];
  }

  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.isLoading.set(true);
    this.errorMessage.set(null);

    const email = this.emailCtrl.value as string;
    const password = this.passwordCtrl.value as string;

    this.authService.register(email, password).subscribe({
      next: () => {
        this.isLoading.set(false);
        this.router.navigate(['/login']);
      },
      error: (err: unknown) => {
        this.isLoading.set(false);
        if (err instanceof HttpErrorResponse) {
          if (err.status === 409) {
            this.errorMessage.set('Email ya registrado');
          } else if (err.status === 422) {
            const serverMessage = (err.error as { error?: string })?.error;
            this.errorMessage.set(serverMessage ?? 'Datos inválidos');
          } else {
            this.errorMessage.set('Error al registrarse');
          }
        } else {
          this.errorMessage.set('Error al registrarse');
        }
      },
    });
  }
}
