"use client";

import type { FilterStatus, FilterTipo } from "@/types/media";

interface Props {
  filterTipo: FilterTipo;
  filterStatus: FilterStatus;
  onFilterTipoChange: (value: FilterTipo) => void;
  onFilterStatusChange: (value: FilterStatus) => void;
}

const tipoOptions: { value: FilterTipo; label: string }[] = [
  { value: "todos", label: "Todos" },
  { value: "movie", label: "Películas" },
  { value: "series", label: "Series" },
];

const statusOptions: { value: FilterStatus; label: string }[] = [
  { value: "todos", label: "Todos" },
  { value: "pendiente", label: "Pendiente" },
  { value: "visto", label: "Vistos" },
];

export function FilterPanel({ filterTipo, filterStatus, onFilterTipoChange, onFilterStatusChange }: Props) {
  return (
    <div className="flex flex-wrap gap-4">
      <div className="flex gap-1 rounded-lg border border-zinc-200 p-1 dark:border-zinc-800">
        {tipoOptions.map((opt) => (
          <button
            key={opt.value}
            type="button"
            onClick={() => onFilterTipoChange(opt.value)}
            className={`rounded-md px-3 py-1.5 text-sm transition ${
              filterTipo === opt.value
                ? "bg-accent text-white"
                : "text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
            }`}
          >
            {opt.label}
          </button>
        ))}
      </div>
      <div className="flex gap-1 rounded-lg border border-zinc-200 p-1 dark:border-zinc-800">
        {statusOptions.map((opt) => (
          <button
            key={opt.value}
            type="button"
            onClick={() => onFilterStatusChange(opt.value)}
            className={`rounded-md px-3 py-1.5 text-sm transition ${
              filterStatus === opt.value
                ? "bg-accent text-white"
                : "text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
            }`}
          >
            {opt.label}
          </button>
        ))}
      </div>
    </div>
  );
}
