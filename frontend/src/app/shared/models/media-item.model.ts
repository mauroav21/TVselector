export interface MediaItem {
  id: number;
  id_imdb: string;
  titulo: string;
  tipo: 'movie' | 'series';
  poster_url: string | null;
  status: 'pendiente' | 'visto';
  rating: number | null; // 1–5 | null
  user_id: number;
}

export interface SearchResult {
  id_imdb: string;
  titulo: string;
  tipo: 'movie' | 'series';
  poster_url: string | null;
}

export type FilterTipo = 'todos' | 'movie' | 'series';
export type FilterStatus = 'todos' | 'pendiente' | 'visto';
