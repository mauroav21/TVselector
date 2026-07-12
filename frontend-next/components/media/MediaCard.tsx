"use client";

import type { MediaItem } from "@/types/media";

interface Props {
  item: MediaItem;
  onStatusChange: (status: MediaItem["status"]) => void;
  onRatingChange: (rating: number) => void;
  onDelete: () => void;
}

const STATUS_CYCLE: Record<MediaItem["status"], MediaItem["status"]> = {
  pendiente: "en_progreso",
  en_progreso: "visto",
  visto: "pendiente",
};

const STATUS_LABEL: Record<MediaItem["status"], string> = {
  pendiente: "Pendiente",
  en_progreso: "En progreso",
  visto: "✓ Vista",
};

const STATUS_STYLE: Record<MediaItem["status"], string> = {
  pendiente:
    "bg-zinc-100 text-zinc-500 hover:bg-zinc-200 dark:bg-surface-800 dark:text-zinc-400 dark:hover:bg-white/10",
  en_progreso: "bg-amber-500/10 text-amber-600 dark:text-amber-400",
  visto: "bg-accent/10 text-accent",
};

/** Renders titulo/tipo/status/poster/rating; shows "–" when rating is null (Property 20). */
export function MediaCard({ item, onStatusChange, onRatingChange, onDelete }: Props) {
  return (
    <div className="group shadow-elevation-1 hover:shadow-elevation-3 flex flex-col overflow-hidden rounded-2xl border border-black/5 bg-white transition-all duration-300 ease-out hover:-translate-y-1 dark:border-white/10 dark:bg-surface-900">
      <div className="relative aspect-2/3 w-full overflow-hidden bg-zinc-100 dark:bg-surface-800">
        {item.poster_url ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={item.poster_url}
            alt={item.titulo}
            loading="lazy"
            className="h-full w-full object-cover transition-transform duration-500 ease-out group-hover:scale-[1.04]"
          />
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

        <button
          type="button"
          onClick={onDelete}
          aria-label="Eliminar"
          className="absolute top-2 right-2 flex h-7 w-7 items-center justify-center rounded-full bg-black/40 text-white opacity-0 backdrop-blur-md transition-all duration-200 hover:bg-black/60 active:scale-90 group-hover:opacity-100"
        >
          <svg className="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <div className="flex flex-1 flex-col gap-2 p-3">
        <h3 className="line-clamp-2 text-sm leading-snug font-medium text-zinc-900 dark:text-zinc-100">
          {item.titulo}
        </h3>
        <span className="w-fit rounded-full bg-zinc-100 px-2 py-0.5 text-xs font-medium text-zinc-500 dark:bg-surface-800 dark:text-zinc-400">
          {item.tipo === "movie" ? "Película" : "Serie"}
        </span>

        <button
          type="button"
          onClick={() => onStatusChange(STATUS_CYCLE[item.status])}
          title="Cambiar estado"
          className={`w-fit rounded-full px-2.5 py-0.5 text-xs font-medium transition-all duration-200 active:scale-95 ${STATUS_STYLE[item.status]}`}
        >
          {STATUS_LABEL[item.status]}
        </button>

        <div className="mt-auto flex items-center gap-2 pt-1">
          <span className="text-sm font-medium tabular-nums text-zinc-400 dark:text-zinc-500">
            {item.rating ?? "–"}
          </span>
          <div className="flex gap-0.5" aria-label="rating">
            {[1, 2, 3, 4, 5].map((n) => (
              <button
                key={n}
                type="button"
                onClick={() => onRatingChange(n)}
                aria-label={`Calificar ${n}`}
                className="transition-transform duration-150 active:scale-90"
              >
                <svg
                  className={`h-4 w-4 transition-colors duration-150 ${
                    n <= (item.rating ?? 0)
                      ? "fill-accent text-accent"
                      : "fill-none text-zinc-300 hover:text-accent/60 dark:text-zinc-700"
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
      </div>
    </div>
  );
}
