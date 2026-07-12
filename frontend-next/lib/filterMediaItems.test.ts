import fc from "fast-check";
import { describe, expect, it } from "vitest";
import type { MediaItem } from "@/types/media";
import { filterMediaItems } from "./filterMediaItems";

const mediaItemArb: fc.Arbitrary<MediaItem> = fc.record({
  id: fc.uuid(),
  user_id: fc.uuid(),
  id_imdb: fc.string({ minLength: 1, maxLength: 20 }),
  titulo: fc.string({ minLength: 1, maxLength: 40 }),
  tipo: fc.constantFrom("movie", "series"),
  poster_url: fc.option(fc.webUrl(), { nil: null }),
  status: fc.constantFrom("pendiente", "en_progreso", "visto"),
  rating: fc.option(fc.integer({ min: 1, max: 5 }), { nil: null }),
  created_at: fc.constant("2024-01-01T00:00:00Z"),
  updated_at: fc.constant("2024-01-01T00:00:00Z"),
});

describe("filterMediaItems", () => {
  // Feature: movies-series-manager, Property 19: the result contains exactly
  // the items satisfying both filters simultaneously (AND logic), and is a
  // pure computation (no HTTP call happens inside this function at all).
  it("applies AND logic across both filters for any combination", () => {
    fc.assert(
      fc.property(
        fc.array(mediaItemArb, { maxLength: 30 }),
        fc.constantFrom(...(["todos", "movie", "series"] as const)),
        fc.constantFrom(...(["todos", "pendiente", "en_progreso", "visto"] as const)),
        (items, filterTipo, filterStatus) => {
          const result = filterMediaItems(items, filterTipo, filterStatus);
          const expected = items.filter(
            (i) =>
              (filterTipo === "todos" || i.tipo === filterTipo) &&
              (filterStatus === "todos" || i.status === filterStatus),
          );
          expect(result).toEqual(expected);
        },
      ),
      { numRuns: 100 },
    );
  });
});
