import type { MediaItem, SearchResult } from "@/types/media";
import { apiFetch } from "./client";

export interface CreateMediaRequest {
  id_imdb: string;
  titulo: string;
  tipo: "movie" | "series";
  poster_url?: string | null;
}

export interface PatchMediaRequest {
  status?: "pendiente" | "en_progreso" | "visto";
  rating?: number;
}

export function getAll(): Promise<MediaItem[]> {
  return apiFetch("/media");
}

export function create(item: CreateMediaRequest): Promise<MediaItem> {
  return apiFetch("/media", { method: "POST", body: JSON.stringify(item) });
}

export function patch(id: string, data: PatchMediaRequest): Promise<MediaItem> {
  return apiFetch(`/media/${id}`, { method: "PATCH", body: JSON.stringify(data) });
}

export function remove(id: string): Promise<void> {
  return apiFetch(`/media/${id}`, { method: "DELETE" });
}

export function search(query: string, signal?: AbortSignal): Promise<SearchResult[]> {
  return apiFetch(`/search?q=${encodeURIComponent(query)}`, { signal });
}
