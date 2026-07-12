"use client";

import { useDebouncedSearch } from "@/lib/hooks/useDebouncedSearch";
import type { SearchResult } from "@/types/media";

export function SearchBar({ onAdd }: { onAdd: (result: SearchResult) => void }) {
  const { query, setQuery, results, isLoading, error } = useDebouncedSearch();

  return (
    <div className="relative">
      <input
        type="text"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        placeholder="Buscar películas o series..."
        className="w-full rounded-lg border border-zinc-200 bg-white px-4 py-2.5 text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-accent focus:outline-none focus:ring-1 focus:ring-accent dark:border-zinc-800 dark:bg-surface-900 dark:text-zinc-100"
      />

      {isLoading && (
        <div className="absolute right-3 top-1/2 -translate-y-1/2">
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-accent border-t-transparent" />
        </div>
      )}

      {error && <p className="mt-1 text-sm text-red-500">{error}</p>}

      {results.length > 0 && (
        <ul className="absolute z-10 mt-1 max-h-80 w-full overflow-y-auto rounded-lg border border-zinc-200 bg-white shadow-lg dark:border-zinc-800 dark:bg-surface-900">
          {results.map((r) => (
            <li key={r.id_imdb}>
              <button
                type="button"
                onClick={() => onAdd(r)}
                className="flex w-full items-center gap-3 px-4 py-2 text-left text-sm hover:bg-zinc-50 dark:hover:bg-surface-800"
              >
                <span className="flex-1 truncate text-zinc-900 dark:text-zinc-100">{r.titulo}</span>
                <span className="text-xs text-zinc-400">{r.tipo === "movie" ? "Película" : "Serie"}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
