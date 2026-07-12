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
import type { FilterStatus, FilterTipo, MediaItem, SearchResult } from "@/types/media";

function MediaPageContent() {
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

  const handleAdd = useCallback(async (result: SearchResult) => {
    try {
      const created = await mediaApi.create({
        id_imdb: result.id_imdb,
        titulo: result.titulo,
        tipo: result.tipo,
        poster_url: result.poster_url,
      });
      setAllItems((items) => [...items, created]);
    } catch (err) {
      // 409 means it's already in the list — nothing to do, it's already displayed.
      if (!(err instanceof ApiError && err.status === 409)) {
        console.error(err);
      }
    }
  }, []);

  const handleStatusChange = useCallback(async (item: MediaItem, status: "pendiente" | "visto") => {
    const updated = await mediaApi.patch(item.id, { status });
    setAllItems((items) => items.map((i) => (i.id === updated.id ? updated : i)));
  }, []);

  const handleRatingChange = useCallback(async (item: MediaItem, rating: number) => {
    const updated = await mediaApi.patch(item.id, { rating });
    setAllItems((items) => items.map((i) => (i.id === updated.id ? updated : i)));
  }, []);

  const handleDelete = useCallback(async (item: MediaItem) => {
    await mediaApi.remove(item.id);
    setAllItems((items) => items.filter((i) => i.id !== item.id));
  }, []);

  return (
    <div className="min-h-screen bg-white dark:bg-surface-950">
      <NavBar />
      <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
        <div className="mb-8 max-w-2xl">
          <SearchBar onAdd={handleAdd} />
        </div>
        <div className="mb-8">
          <FilterPanel
            filterTipo={filterTipo}
            filterStatus={filterStatus}
            onFilterTipoChange={setFilterTipo}
            onFilterStatusChange={setFilterStatus}
          />
        </div>

        {filteredItems.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-24 text-center">
            <p className="text-lg font-medium text-zinc-400 dark:text-zinc-500">
              No hay items que coincidan con los filtros
            </p>
            <p className="mt-1 text-sm text-zinc-400 dark:text-zinc-600">
              Intenta buscar algo o cambia los filtros
            </p>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-5 sm:grid-cols-3 md:grid-cols-4 xl:grid-cols-5 2xl:grid-cols-6">
            {filteredItems.map((item) => (
              <MediaCard
                key={item.id}
                item={item}
                onStatusChange={(status) => handleStatusChange(item, status)}
                onRatingChange={(rating) => handleRatingChange(item, rating)}
                onDelete={() => handleDelete(item)}
              />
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
