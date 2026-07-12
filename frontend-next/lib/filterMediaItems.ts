import type { FilterStatus, FilterTipo, MediaItem } from "@/types/media";

/**
 * Pure AND-logic filter, ported line-for-line from the Angular `computed()`
 * in media-list.component.ts. No side effects, no HTTP — kept isolated here
 * so it's directly unit/property-testable (Property 19).
 */
export function filterMediaItems(
  items: MediaItem[],
  filterTipo: FilterTipo,
  filterStatus: FilterStatus,
): MediaItem[] {
  let result = items;
  if (filterTipo !== "todos") {
    result = result.filter((i) => i.tipo === filterTipo);
  }
  if (filterStatus !== "todos") {
    result = result.filter((i) => i.status === filterStatus);
  }
  return result;
}
