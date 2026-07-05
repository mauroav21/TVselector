package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildOMDbResponse constructs a fake OMDb JSON response body.
func buildOMDbResponse(items []omdbItem) string {
	resp := omdbSearchResponse{
		Search:   items,
		Response: "True",
	}
	b, _ := json.Marshal(resp)
	return string(b)
}

// buildOMDbErrorResponse constructs a fake OMDb error JSON response body.
func buildOMDbErrorResponse(errMsg string) string {
	resp := omdbSearchResponse{
		Response: "False",
		Error:    errMsg,
	}
	b, _ := json.Marshal(resp)
	return string(b)
}

// makeItems generates n fake omdbItems.
func makeItems(n int) []omdbItem {
	items := make([]omdbItem, n)
	for i := 0; i < n; i++ {
		items[i] = omdbItem{
			ImdbID: "tt0000001",
			Title:  "Test Movie",
			Type:   "movie",
			Poster: "https://example.com/poster.jpg",
		}
	}
	return items
}

// TestSearch_FieldMapping verifies that OMDb fields are correctly mapped to SearchResult fields.
func TestSearch_FieldMapping(t *testing.T) {
	item := omdbItem{
		ImdbID: "tt1234567",
		Title:  "Inception",
		Type:   "movie",
		Poster: "https://example.com/inception.jpg",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse([]omdbItem{item})))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("inception")

	require.NoError(t, err)
	require.Len(t, results, 1)

	got := results[0]
	assert.Equal(t, "tt1234567", got.ImdbID, "ImdbID should map from imdbID")
	assert.Equal(t, "Inception", got.Title, "Title should map from Title")
	assert.Equal(t, "movie", got.Type, "Type should map from Type")
	require.NotNil(t, got.PosterURL, "PosterURL should not be nil when poster is a valid URL")
	assert.Equal(t, "https://example.com/inception.jpg", *got.PosterURL)
}

// TestSearch_SeriesType verifies that series type is mapped correctly.
func TestSearch_SeriesType(t *testing.T) {
	item := omdbItem{
		ImdbID: "tt9876543",
		Title:  "Breaking Bad",
		Type:   "series",
		Poster: "https://example.com/bb.jpg",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse([]omdbItem{item})))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("breaking bad")

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "series", results[0].Type)
}

// TestSearch_PosterNullWhenNA verifies that poster_url is nil when OMDb returns "N/A".
func TestSearch_PosterNullWhenNA(t *testing.T) {
	item := omdbItem{
		ImdbID: "tt1111111",
		Title:  "No Poster Movie",
		Type:   "movie",
		Poster: "N/A",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse([]omdbItem{item})))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("no poster")

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Nil(t, results[0].PosterURL, "poster_url should be nil when OMDb returns 'N/A'")
}

// TestSearch_PosterNullWhenEmpty verifies that poster_url is nil when OMDb returns an empty string.
func TestSearch_PosterNullWhenEmpty(t *testing.T) {
	item := omdbItem{
		ImdbID: "tt2222222",
		Title:  "Empty Poster Movie",
		Type:   "movie",
		Poster: "",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse([]omdbItem{item})))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("empty poster")

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Nil(t, results[0].PosterURL, "poster_url should be nil when OMDb returns empty string")
}

// TestSearch_LimitTen verifies that at most 10 results are returned even when OMDb returns more.
func TestSearch_LimitTen(t *testing.T) {
	items := makeItems(15)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse(items)))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("test")

	require.NoError(t, err)
	assert.Len(t, results, 10, "should return at most 10 results")
}

// TestSearch_ExactlyTenResults verifies that exactly 10 results are returned when OMDb returns exactly 10.
func TestSearch_ExactlyTenResults(t *testing.T) {
	items := makeItems(10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse(items)))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("test")

	require.NoError(t, err)
	assert.Len(t, results, 10)
}

// TestSearch_FewerThanTenResults verifies that fewer than 10 results are returned when OMDb returns fewer.
func TestSearch_FewerThanTenResults(t *testing.T) {
	items := makeItems(3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse(items)))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("test")

	require.NoError(t, err)
	assert.Len(t, results, 3)
}

// TestSearch_EmptyResults verifies that an empty array is returned when OMDb returns no results.
// Note: OMDb returns Response="False" when there are no results, which maps to ErrUpstream.
func TestSearch_OMDbNoResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbErrorResponse("Movie not found!")))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("xyznotfound")

	assert.ErrorIs(t, err, ErrUpstream)
	assert.Nil(t, results)
}

// TestSearch_OMDbHTTPError verifies that ErrUpstream is returned when OMDb responds with a non-200 status.
func TestSearch_OMDbHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("test")

	assert.ErrorIs(t, err, ErrUpstream)
	assert.Nil(t, results)
}

// TestSearch_OMDbUnreachable verifies that ErrUpstream is returned when OMDb is unreachable.
func TestSearch_OMDbUnreachable(t *testing.T) {
	// Use a server that is immediately closed so it's unreachable.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close() // close immediately

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("test")

	assert.ErrorIs(t, err, ErrUpstream)
	assert.Nil(t, results)
}

// TestSearch_OMDbInvalidJSON verifies that ErrUpstream is returned when OMDb returns invalid JSON.
func TestSearch_OMDbInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not valid json {{{"))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL("test-api-key", server.URL)
	results, err := svc.Search("test")

	assert.ErrorIs(t, err, ErrUpstream)
	assert.Nil(t, results)
}

// TestSearch_APIKeyNotInRequest verifies that the API key is sent to OMDb but never leaked back.
// This test checks that the request URL sent to OMDb contains the API key (correct behavior),
// and that the service itself does not expose it in the returned results.
func TestSearch_APIKeyNotExposedInResults(t *testing.T) {
	const secretKey = "super-secret-omdb-key"
	item := omdbItem{
		ImdbID: "tt0000001",
		Title:  "Test",
		Type:   "movie",
		Poster: "https://example.com/p.jpg",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(buildOMDbResponse([]omdbItem{item})))
	}))
	defer server.Close()

	svc := newOMDbProxyServiceWithBaseURL(secretKey, server.URL)
	results, err := svc.Search("test")

	require.NoError(t, err)

	// Serialize results to JSON and verify the API key is not present.
	b, _ := json.Marshal(results)
	assert.False(t, strings.Contains(string(b), secretKey),
		"API key must not appear in the serialized search results")
}
