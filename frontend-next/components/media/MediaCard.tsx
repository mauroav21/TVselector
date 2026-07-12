"use client";

import type { MediaItem } from "@/types/media";

interface Props {
  item: MediaItem;
  onStatusChange: (status: "pendiente" | "visto") => void;
  onRatingChange: (rating: number) => void;
  onDelete: () => void;
}

/** Renders titulo/tipo/status/poster/rating; shows "–" when rating is null (Property 20). */
export function MediaCard({ item, onStatusChange, onRatingChange, onDelete }: Props) {
  return (
    <div className="group flex flex-col overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm transition hover:shadow-md dark:border-zinc-800 dark:bg-surface-900">
      <div className="aspect-2/3 w-full bg-zinc-100 dark:bg-surface-800">
        {item.poster_url ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={item.poster_url} alt={item.titulo} className="h-full w-full object-cover" />
        ) : (
          <div className="flex h-full w-full items-center justify-center text-zinc-400 dark:text-zinc-600">
            <svg className="h-12 w-12" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1}>
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M7 4v16M17 4v16M3 8h4m10 0h4M3 12h18M3 16h4m10 0h4M4 20h16a1 1 0 001-1V5a1 1 0 00-1-1H4a1 1 0 00-1 1v14a1 1 0 001 1z"
              />
            </svg>
          </div>
        )}
      </div>
      <div className="flex flex-1 flex-col gap-2 p-3">
        <h3 className="line-clamp-2 text-sm font-medium text-zinc-900 dark:text-zinc-100">{item.titulo}</h3>
        <span className="w-fit rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-500 dark:bg-surface-800 dark:text-zinc-400">
          {item.tipo === "movie" ? "Película" : "Serie"}
        </span>

        <button
          type="button"
          onClick={() => onStatusChange(item.status === "pendiente" ? "visto" : "pendiente")}
          className={`w-fit rounded-full px-2 py-0.5 text-xs font-medium transition ${
            item.status === "visto"
              ? "bg-accent/10 text-accent"
              : "bg-zinc-100 text-zinc-500 dark:bg-surface-800 dark:text-zinc-400"
          }`}
        >
          {item.status === "visto" ? "Vista" : "Pendiente"}
        </button>

        <div className="mt-auto flex items-center justify-between pt-1">
          <div className="flex items-center gap-2">
            <span className="text-sm font-medium tabular-nums text-zinc-500 dark:text-zinc-400">
              {item.rating ?? "–"}
            </span>
            <div className="flex gap-0.5" aria-label="rating">
              {[1, 2, 3, 4, 5].map((n) => (
                <button key={n} type="button" onClick={() => onRatingChange(n)} aria-label={`Calificar ${n}`}>
                  <svg
                    className={`h-4 w-4 ${
                      n <= (item.rating ?? 0) ? "fill-accent text-accent" : "fill-none text-zinc-300 dark:text-zinc-700"
                    }`}
                    viewBox="0 0 20 20"
                    stroke="currentColor"
                  >
                    <path d="M10 1.5l2.6 5.6 6.1.6-4.6 4.1 1.3 6-5.4-3.2-5.4 3.2 1.3-6-4.6-4.1 6.1-.6z" />
                  </svg>
                </button>
              ))}
            </div>
          </div>
          <button
            type="button"
            onClick={onDelete}
            aria-label="Eliminar"
            className="text-zinc-400 transition hover:text-red-500 dark:text-zinc-600"
          >
            <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
              />
            </svg>
          </button>
        </div>
      </div>
    </div>
  );
}
