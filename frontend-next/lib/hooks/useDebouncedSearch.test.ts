import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useDebouncedSearch } from "./useDebouncedSearch";

vi.mock("@/lib/api/media", () => ({
  search: vi.fn(() => Promise.resolve([])),
}));

import * as mediaApi from "@/lib/api/media";

describe("useDebouncedSearch", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.mocked(mediaApi.search).mockClear();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  // Feature: movies-series-manager, Property 18: any sequence of keystrokes
  // occurring within a 400ms window results in exactly 1 HTTP request.
  it("fires exactly one search request for a burst of keystrokes within 400ms", async () => {
    const { result } = renderHook(() => useDebouncedSearch());

    for (const chunk of ["r", "re", "rea", "real"]) {
      act(() => {
        result.current.setQuery(chunk);
      });
      act(() => {
        vi.advanceTimersByTime(100);
      });
    }

    await act(async () => {
      vi.advanceTimersByTime(400);
    });

    expect(mediaApi.search).toHaveBeenCalledTimes(1);
    expect(mediaApi.search).toHaveBeenCalledWith("real", expect.anything());
  });

  it("does not search below the minimum query length", async () => {
    const { result } = renderHook(() => useDebouncedSearch());
    act(() => {
      result.current.setQuery("r");
    });
    await act(async () => {
      vi.advanceTimersByTime(500);
    });
    expect(mediaApi.search).not.toHaveBeenCalled();
  });
});
