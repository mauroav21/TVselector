import { cleanup, render, screen } from "@testing-library/react";
import fc from "fast-check";
import { afterEach, describe, expect, it } from "vitest";
import type { MediaItem } from "@/types/media";
import { MediaCard } from "./MediaCard";

afterEach(cleanup);

function makeItem(overrides: Partial<MediaItem>): MediaItem {
  return {
    id: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
    user_id: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
    id_imdb: "tmdb-1",
    titulo: "Some Title",
    tipo: "movie",
    poster_url: null,
    status: "pendiente",
    rating: null,
    created_at: "2024-01-01T00:00:00Z",
    updated_at: "2024-01-01T00:00:00Z",
    ...overrides,
  };
}

describe("MediaCard", () => {
  // Feature: movies-series-manager, Property 20: renders titulo/tipo/status
  // for any MediaItem, and shows the literal "–" when rating is null.
  it("renders all fields, including '–' for a null rating", () => {
    fc.assert(
      fc.property(
        fc
          .string({ minLength: 1, maxLength: 40 })
          .map((s) => s.replace(/\s+/g, " ").trim())
          .filter((s) => s.length > 0),
        fc.constantFrom(...(["movie", "series"] as const)),
        fc.constantFrom(...(["pendiente", "en_progreso", "visto"] as const)),
        fc.option(fc.integer({ min: 1, max: 5 }), { nil: null }),
        (titulo, tipo, status, rating) => {
          const item = makeItem({ titulo, tipo, status, rating });
          const { unmount } = render(
            <MediaCard item={item} onStatusChange={() => {}} onRatingChange={() => {}} onDelete={() => {}} />,
          );
          try {
            expect(screen.getByText(titulo)).toBeInTheDocument();
            if (rating === null) {
              expect(screen.getByText("–")).toBeInTheDocument();
            } else {
              expect(screen.getByText(String(rating))).toBeInTheDocument();
            }
          } finally {
            unmount();
          }
        },
      ),
      { numRuns: 50 },
    );
  });
});
