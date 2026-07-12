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
  { value: "en_progreso", label: "En progreso" },
  { value: "visto", label: "Vistos" },
];

function Segmented<T extends string>({
  options,
  value,
  onChange,
}: {
  options: { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
}) {
  return (
    <div className="inline-flex gap-0.5 rounded-full border border-black/5 bg-black/[0.03] p-1 dark:border-white/10 dark:bg-white/5">
      {options.map((opt) => (
        <button
          key={opt.value}
          type="button"
          onClick={() => onChange(opt.value)}
          aria-pressed={value === opt.value}
          className={`rounded-full px-3.5 py-1.5 text-sm font-medium transition-all duration-200 active:scale-95 ${
            value === opt.value
              ? "shadow-elevation-1 bg-white text-zinc-900 dark:bg-zinc-100 dark:text-zinc-900"
              : "text-zinc-500 hover:text-zinc-800 dark:text-zinc-400 dark:hover:text-zinc-200"
          }`}
        >
          {opt.label}
        </button>
      ))}
    </div>
  );
}

export function FilterPanel({ filterTipo, filterStatus, onFilterTipoChange, onFilterStatusChange }: Props) {
  return (
    <div className="flex flex-wrap gap-3">
      <Segmented options={tipoOptions} value={filterTipo} onChange={onFilterTipoChange} />
      <Segmented options={statusOptions} value={filterStatus} onChange={onFilterStatusChange} />
    </div>
  );
}
