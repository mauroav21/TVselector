"use client";

import { useCallback, useEffect, useState } from "react";
import { AuthGuard } from "@/components/auth/AuthGuard";
import { NavBar } from "@/components/layout/NavBar";
import { FilterPanel } from "@/components/media/FilterPanel";
import { MediaCard } from "@/components/media/MediaCard";
import { SearchBar } from "@/components/media/SearchBar";
import { ApiError } from "@/lib/api/client";
import * as mediaApi from "@/lib/api/media";
import { filterMediaItems } from "@/lib/filterMediaItems";
import { useToast } from "@/lib/hooks/useToast";
import type { FilterStatus, FilterTipo, MediaItem, SearchResult } from "@/types/media";

function MediaPageContent() {
  const { showToast } = useToast();
  const [allItems, setAllItems] = useState<MediaItem[]>([]);
  const [filterTipo, setFilterTipo] = useState<FilterTipo>("todos");
  const [filterStatus, setFilterStatus] = useState<FilterStatus>("todos");

  useEffect(() => {
    mediaApi
      .getAll()
      .then(setAllItems)
      .catch(() => {});
  }, []);

  // Property 19: purely derived, no HTTP request triggered by filter changes.
  const filteredItems = filterMediaItems(allItems, filterTipo, filterStatus);

  const handleAdd = useCallback(
    async (result: SearchResult) => {
      try {
        const created = await mediaApi.create({
          id_imdb: result.id_imdb,
          titulo: result.titulo,
          tipo: result.tipo,
          poster_url: result.poster_url,
        });
        setAllItems((items) => [...items, created]);
        showToast(`"${result.titulo}" agregada a tu lista`);
      } catch (err) {
        if (err instanceof ApiError && err.status === 409) {
          showToast(`"${result.titulo}" ya está en tu lista`);
        } else {
          showToast("No se pudo agregar. Intenta de nuevo.", "error");
        }
      }
    },
    [showToast],
  );

  const handleStatusChange = useCallback(async (item: MediaItem, status: "pendiente" | "visto") => {
    const updated = await mediaApi.patch(item.id, { status });
    setAllItems((items) => items.map((i) => (i.id === updated.id ? updated : i)));
  }, []);

  const handleRatingChange = useCallback(async (item: MediaItem, rating: number) => {
    const updated = await mediaApi.patch(item.id, { rating });
    setAllItems((items) => items.map((i) => (i.id === updated.id ? updated : i)));
  }, []);

  const handleDelete = useCallback(
    async (item: MediaItem) => {
      await mediaApi.remove(item.id);
      setAllItems((items) => items.filter((i) => i.id !== item.id));
      showToast(`"${item.titulo}" eliminada`);
    },
    [showToast],
  );

  return (
    <div className="min-h-screen">
      <NavBar />
      <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
        <div className="animate-fade-up relative z-20 mb-8 max-w-2xl">
          <SearchBar onAdd={handleAdd} />
        </div>
        <div className="animate-fade-up relative z-10 mb-8" style={{ animationDelay: "60ms" }}>
          <FilterPanel
            filterTipo={filterTipo}
            filterStatus={filterStatus}
            onFilterTipoChange={setFilterTipo}
            onFilterStatusChange={setFilterStatus}
          />
        </div>

        {filteredItems.length === 0 ? (
          <div className="animate-fade-in flex flex-col items-center justify-center py-24 text-center">
            <svg
              className="mb-4 h-14 w-14 text-zinc-300 dark:text-zinc-700"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              strokeWidth={1}
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M7 4v16M17 4v16M3 8h4m10 0h4M3 12h18M3 16h4m10 0h4M4 20h16a1 1 0 001-1V5a1 1 0 00-1-1H4a1 1 0 00-1 1v14a1 1 0 001 1z"
              />
            </svg>
            <p className="text-lg font-medium text-zinc-400 dark:text-zinc-500">
              No hay items que coincidan con los filtros
            </p>
            <p className="mt-1 text-sm text-zinc-400 dark:text-zinc-600">
              Intenta buscar algo o cambia los filtros
            </p>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-5 sm:grid-cols-3 md:grid-cols-4 xl:grid-cols-5 2xl:grid-cols-6">
            {filteredItems.map((item, i) => (
              <div key={item.id} className="animate-fade-up" style={{ animationDelay: `${Math.min(i, 12) * 30}ms` }}>
                <MediaCard
                  item={item}
                  onStatusChange={(status) => handleStatusChange(item, status)}
                  onRatingChange={(rating) => handleRatingChange(item, rating)}
                  onDelete={() => handleDelete(item)}
                />
              </div>
            ))}
          </div>
        )}
      </main>
    </div>
  );
}

export default function MediaPage() {
  return (
    <AuthGuard>
      <MediaPageContent />
    </AuthGuard>
  );
}
