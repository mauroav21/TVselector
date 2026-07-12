"use client";

import { useAuth } from "@/lib/hooks/useAuth";
import { useScrolled } from "@/lib/hooks/useScrolled";
import { useTheme } from "@/lib/hooks/useTheme";

export function NavBar() {
  const { currentUser, logout } = useAuth();
  const { isDark, toggle } = useTheme();
  const scrolled = useScrolled();

  return (
    <header
      className={`sticky top-0 z-40 transition-[background-color,border-color,box-shadow] duration-300 ${
        scrolled
          ? "shadow-elevation-1 border-b border-black/5 bg-white/70 backdrop-blur-xl dark:border-white/10 dark:bg-surface-950/70"
          : "border-b border-transparent bg-transparent"
      }`}
    >
      <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4 sm:px-6">
        <h1 className="text-xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
          <span className="text-accent">TV</span>Selector
        </h1>
        <div className="flex items-center gap-1.5">
          {currentUser && (
            <span className="mr-1 hidden text-sm text-zinc-500 sm:inline dark:text-zinc-400">
              {currentUser.email}
            </span>
          )}
          <button
            onClick={toggle}
            aria-label="Cambiar tema"
            className="rounded-full p-2.5 text-zinc-500 transition-colors duration-200 hover:bg-black/5 active:scale-90 dark:text-zinc-400 dark:hover:bg-white/10"
          >
            {isDark ? "☀️" : "🌙"}
          </button>
          <button
            onClick={logout}
            className="rounded-full border border-black/10 px-3.5 py-1.5 text-sm font-medium text-zinc-600 transition-all duration-200 hover:border-black/20 hover:bg-black/5 active:scale-95 dark:border-white/15 dark:text-zinc-300 dark:hover:bg-white/10"
          >
            Salir
          </button>
        </div>
      </div>
    </header>
  );
}
