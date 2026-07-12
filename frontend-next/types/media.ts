export interface MediaItem {
  id: string;
  user_id: string;
  id_imdb: string;
  titulo: string;
  tipo: "movie" | "series";
  poster_url: string | null;
  status: "pendiente" | "en_progreso" | "visto";
  rating: number | null;
  created_at: string;
  updated_at: string;
}

export interface SearchResult {
  id_imdb: string;
  titulo: string;
  tipo: "movie" | "series";
  poster_url: string | null;
}

export type FilterTipo = "todos" | "movie" | "series";
export type FilterStatus = "todos" | "pendiente" | "en_progreso" | "visto";
