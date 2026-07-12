"use client";

import { useEffect, useRef, useState } from "react";
import * as mediaApi from "@/lib/api/media";
import type { SearchResult } from "@/types/media";

const DEBOUNCE_MS = 400;
const MIN_QUERY_LENGTH = 2;

/**
 * Replicates search-bar.component.ts's RxJS pipeline (debounceTime(400) +
 * distinctUntilChanged + switchMap) with plain React: a debounce timeout, a
 * ref tracking the last searched query, and an AbortController that cancels
 * any in-flight request when superseded.
 */
export function useDebouncedSearch() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const lastSearchedQuery = useRef<string | null>(null);
  const abortControllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    if (query.length < MIN_QUERY_LENGTH) {
      setResults([]);
      setError(null);
      setIsLoading(false);
      abortControllerRef.current?.abort();
      lastSearchedQuery.current = null;
      return;
    }

    const timeoutId = setTimeout(() => {
      if (query === lastSearchedQuery.current) return; // distinctUntilChanged
      lastSearchedQuery.current = query;

      abortControllerRef.current?.abort(); // switchMap-style cancellation
      const controller = new AbortController();
      abortControllerRef.current = controller;

      setIsLoading(true);
      setError(null);
      mediaApi
        .search(query, controller.signal)
        .then((r) => {
          setResults(r);
          setIsLoading(false);
        })
        .catch((err: unknown) => {
          if (err instanceof DOMException && err.name === "AbortError") return;
          setError(err instanceof Error ? err.message : "Error en la búsqueda");
          setResults([]);
          setIsLoading(false);
        });
    }, DEBOUNCE_MS);

    return () => clearTimeout(timeoutId);
  }, [query]);

  return { query, setQuery, results, isLoading, error };
}
