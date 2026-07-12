"use client";

import { useDebouncedSearch } from "@/lib/hooks/useDebouncedSearch";
import type { SearchResult } from "@/types/media";

export function SearchBar({ onAdd }: { onAdd: (result: SearchResult) => void }) {
  const { query, setQuery, results, isLoading, error } = useDebouncedSearch();

  return (
    <div className="relative">
      <svg
        className="pointer-events-none absolute top-1/2 left-4 h-4 w-4 -translate-y-1/2 text-zinc-400"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        strokeWidth={2}
      >
        <path strokeLinecap="round" strokeLinejoin="round" d="M21 21l-4.35-4.35M11 19a8 8 0 100-16 8 8 0 000 16z" />
      </svg>
      <input
        type="text"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        placeholder="Buscar películas o series..."
        className="shadow-elevation-1 focus:shadow-elevation-2 w-full rounded-2xl border border-black/5 bg-white py-3 pr-4 pl-11 text-sm text-zinc-900 placeholder:text-zinc-400 transition-all duration-200 focus:border-accent focus:ring-4 focus:ring-accent/15 focus:outline-none dark:border-white/10 dark:bg-surface-900 dark:text-zinc-100"
      />

      {isLoading && (
        <div className="absolute top-1/2 right-4 -translate-y-1/2">
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-accent border-t-transparent" />
        </div>
      )}

      {error && <p className="animate-fade-in mt-2 px-1 text-sm text-red-500">{error}</p>}

      {results.length > 0 && (
        <ul className="animate-fade-up shadow-elevation-3 absolute z-10 mt-2 max-h-96 w-full overflow-y-auto rounded-2xl border border-black/5 bg-white/90 p-1.5 backdrop-blur-xl dark:border-white/10 dark:bg-surface-900/90">
          {results.map((r) => (
            <li key={r.id_imdb}>
              <button
                type="button"
                onClick={() => onAdd(r)}
                className="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm transition-colors duration-150 hover:bg-black/5 active:bg-black/10 dark:hover:bg-white/10 dark:active:bg-white/15"
              >
                {r.poster_url ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img src={r.poster_url} alt="" className="h-11 w-8 shrink-0 rounded-md object-cover" />
                ) : (
                  <div className="h-11 w-8 shrink-0 rounded-md bg-zinc-100 dark:bg-surface-800" />
                )}
                <span className="flex-1 truncate text-zinc-900 dark:text-zinc-100">{r.titulo}</span>
                <span className="shrink-0 rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-500 dark:bg-surface-800 dark:text-zinc-400">
                  {r.tipo === "movie" ? "Película" : "Serie"}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
