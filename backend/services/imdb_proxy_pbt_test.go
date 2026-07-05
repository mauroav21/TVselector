package services

// Feature: movies-series-manager
// Property-based tests for the OMDb proxy service (Property 8).
// Uses pgregory.net/rapid for property generation.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"
)

// ─── helpers ─────────────────────────────────────────────────────────────────

// buildPBTOMDbResponseWithNAPosters constructs a fake OMDb response with n items
// where every third item has "N/A" as the poster (to exercise null mapping).
func buildPBTOMDbResponseWithNAPosters(n int) string {
	items := make([]omdbItem, n)
	for i := 0; i < n; i++ {
		// Alternate between movie and series to exercise both types.
		typ := "movie"
		if i%2 == 1 {
			typ = "series"
		}
		poster := fmt.Sprintf("https://example.com/poster%d.jpg", i)
		if i%3 == 0 {
			poster = "N/A"
		}
		items[i] = omdbItem{
			ImdbID: fmt.Sprintf("tt%07d", i+1),
			Title:  fmt.Sprintf("Title %d", i+1),
			Type:   typ,
			Poster: poster,
		}
	}
	resp := omdbSearchResponse{
		Search:   items,
		Response: "True",
	}
	b, _ := json.Marshal(resp)
	return string(b)
}

// ─── Property 8: El proxy mapea resultados correctamente y limita a 10 ────────

// TestPBT_Property8_ProxyMapsAndLimitsResults verifies that for any N in [0,50]
// OMDb results, the proxy returns min(N,10) items, each with the required fields.
//
// **Validates: Requirements 3.2, 3.3**
func TestPBT_Property8_ProxyMapsAndLimitsResults(t *testing.T) {
	// Feature: movies-series-manager, Property 8: El proxy mapea resultados correctamente y limita a 10
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 50).Draw(t, "n")

		// When n == 0, OMDb returns Response=False (no results), which maps to ErrUpstream.
		if n == 0 {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				resp := omdbSearchResponse{Response: "False", Error: "Movie not found!"}
				b, _ := json.Marshal(resp)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(b)
			}))
			defer server.Close()

			svc := newOMDbProxyServiceWithBaseURL("test-key", server.URL)
			results, err := svc.Search("test")
			assert.ErrorIs(t, err, ErrUpstream,
				"n=0 (OMDb no results) must return ErrUpstream")
			assert.Nil(t, results)
			return
		}

		// n >= 1: build a response with n items.
		responseBody := buildPBTOMDbResponseWithNAPosters(n)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(responseBody))
		}))
		defer server.Close()

		svc := newOMDbProxyServiceWithBaseURL("test-key", server.URL)
		results, err := svc.Search("test")

		assert.NoError(t, err, "n=%d must not return an error", n)

		expectedLen := n
		if expectedLen > 10 {
			expectedLen = 10
		}
		assert.Len(t, results, expectedLen,
			"n=%d: expected %d results, got %d", n, expectedLen, len(results))

		// Verify each result has the required fields with valid values.
		for i, res := range results {
			assert.NotEmpty(t, res.ImdbID,
				"result[%d].id_imdb must not be empty", i)
			assert.NotEmpty(t, res.Title,
				"result[%d].titulo must not be empty", i)
			assert.True(t, res.Type == "movie" || res.Type == "series",
				"result[%d].tipo must be 'movie' or 'series', got %q", i, res.Type)
			// poster_url is either a non-empty string or nil — never an empty string.
			if res.PosterURL != nil {
				assert.NotEmpty(t, *res.PosterURL,
					"result[%d].poster_url must not be an empty string when non-nil", i)
			}
		}
	})
}
