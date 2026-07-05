package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// ErrUpstream is returned when the external API is unreachable or responds with an error.
var ErrUpstream = errors.New("upstream service unavailable")

// SearchResult represents a single search result returned by the proxy.
type SearchResult struct {
	ImdbID    string  `json:"id_imdb"`
	Title     string  `json:"titulo"`
	Type      string  `json:"tipo"`       // "movie" | "series"
	PosterURL *string `json:"poster_url"` // null if not available
}

// IMDbProxyService defines the interface for searching titles via the proxy.
type IMDbProxyService interface {
	Search(query string) ([]SearchResult, error)
}

// tmdbProxyService implements IMDbProxyService using the TMDB API.
type tmdbProxyService struct {
	apiKey     string
	baseURL    string // defaults to "https://api.themoviedb.org"
	imageBase  string // defaults to "https://image.tmdb.org/t/p/w500"
	httpClient *http.Client
}

// NewOMDbProxyService creates a new IMDbProxyService backed by the TMDB API.
// The name is kept for backward compatibility with existing callers.
// The apiKey (Bearer token) is kept server-side and never exposed to clients.
func NewOMDbProxyService(apiKey string) IMDbProxyService {
	return &tmdbProxyService{
		apiKey:    apiKey,
		baseURL:   "https://api.themoviedb.org",
		imageBase: "https://image.tmdb.org/t/p/w500",
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// newTMDbProxyServiceWithBaseURL creates a tmdbProxyService with custom URLs.
// Intended for testing only.
func newTMDbProxyServiceWithBaseURL(apiKey, baseURL, imageBase string) *tmdbProxyService {
	return &tmdbProxyService{
		apiKey:    apiKey,
		baseURL:   baseURL,
		imageBase: imageBase,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// tmdbSearchResponse mirrors the TMDB multi-search response structure.
type tmdbSearchResponse struct {
	Results    []tmdbItem `json:"results"`
	TotalPages int        `json:"total_pages"`
}

// tmdbItem mirrors a single item in the TMDB search results.
type tmdbItem struct {
	ID         int     `json:"id"`
	Title      string  `json:"title"`       // for movies
	Name       string  `json:"name"`        // for TV shows
	MediaType  string  `json:"media_type"`  // "movie" | "tv" | "person"
	PosterPath *string `json:"poster_path"` // null or "/path.jpg"
}

// Search queries the TMDB API for movies and TV shows matching the given query.
// It returns at most 10 results. Returns ErrUpstream if the API is unreachable
// or responds with an error.
func (s *tmdbProxyService) Search(query string) ([]SearchResult, error) {
	reqURL := fmt.Sprintf(
		"%s/3/search/multi?query=%s&include_adult=false&language=es-MX&page=1",
		s.baseURL,
		url.QueryEscape(query),
	)

	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, ErrUpstream
	}

	// TMDB uses Bearer token auth
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, ErrUpstream
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrUpstream
	}

	var tmdbResp tmdbSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmdbResp); err != nil {
		return nil, ErrUpstream
	}

	// Filter to only movies and TV, limit to 10.
	results := make([]SearchResult, 0, 10)
	for _, item := range tmdbResp.Results {
		if len(results) >= 10 {
			break
		}

		// Skip non-movie/tv results (e.g. "person")
		if item.MediaType != "movie" && item.MediaType != "tv" {
			continue
		}

		result := SearchResult{
			ImdbID: fmt.Sprintf("tmdb-%d", item.ID), // Use TMDB ID with prefix
		}

		// TMDB uses "title" for movies and "name" for TV shows
		if item.MediaType == "movie" {
			result.Title = item.Title
			result.Type = "movie"
		} else {
			result.Title = item.Name
			result.Type = "series"
		}

		// Build full poster URL from the relative path
		if item.PosterPath != nil && *item.PosterPath != "" {
			posterURL := s.imageBase + *item.PosterPath
			result.PosterURL = &posterURL
		}

		results = append(results, result)
	}

	return results, nil
}
