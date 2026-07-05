package handlers_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/maurovilarino/tvselector/backend/handlers"
	"github.com/maurovilarino/tvselector/backend/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ─── Mock IMDbProxyService ────────────────────────────────────────────────────

// mockIMDbProxy is a testify mock implementation of services.IMDbProxyService.
type mockIMDbProxy struct {
	mock.Mock
}

func (m *mockIMDbProxy) Search(q string) ([]services.SearchResult, error) {
	args := m.Called(q)
	result := args.Get(0)
	if result == nil {
		return nil, args.Error(1)
	}
	return result.([]services.SearchResult), args.Error(1)
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

// newSearchRouter creates a minimal Gin engine with SearchHandler registered.
func newSearchRouter(proxy services.IMDbProxyService) *gin.Engine {
	r := gin.New()
	r.GET("/search", handlers.SearchHandler(proxy))
	return r
}

// makeSearchRequest performs a GET /search?q=<query> against the given router.
func makeSearchRequest(r *gin.Engine, query string) *httptest.ResponseRecorder {
	path := "/search"
	if query != "" {
		path = "/search?q=" + query
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── Validation tests (400) ───────────────────────────────────────────────────

// TestSearchHandler_EmptyQuery verifies that an empty q parameter returns 400.
// Validates: Requirements 3.4
func TestSearchHandler_EmptyQuery(t *testing.T) {
	proxy := new(mockIMDbProxy)
	r := newSearchRouter(proxy)

	req := httptest.NewRequest(http.MethodGet, "/search?q=", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["error"])

	proxy.AssertNotCalled(t, "Search", mock.Anything)
}

// TestSearchHandler_MissingQuery verifies that a missing q parameter returns 400.
// Validates: Requirements 3.4
func TestSearchHandler_MissingQuery(t *testing.T) {
	proxy := new(mockIMDbProxy)
	r := newSearchRouter(proxy)

	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["error"])

	proxy.AssertNotCalled(t, "Search", mock.Anything)
}

// TestSearchHandler_QueryTooLong verifies that a query exceeding 100 characters returns 400.
// Validates: Requirements 3.4
func TestSearchHandler_QueryTooLong(t *testing.T) {
	proxy := new(mockIMDbProxy)
	r := newSearchRouter(proxy)

	longQuery := strings.Repeat("a", 101)
	req := httptest.NewRequest(http.MethodGet, "/search?q="+longQuery, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["error"])

	proxy.AssertNotCalled(t, "Search", mock.Anything)
}

// TestSearchHandler_QueryExactly100Chars verifies that a query of exactly 100 characters is accepted.
// Validates: Requirements 3.4
func TestSearchHandler_QueryExactly100Chars(t *testing.T) {
	proxy := new(mockIMDbProxy)
	proxy.On("Search", mock.AnythingOfType("string")).Return([]services.SearchResult{}, nil)
	r := newSearchRouter(proxy)

	exactQuery := strings.Repeat("a", 100)
	req := httptest.NewRequest(http.MethodGet, "/search?q="+exactQuery, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	proxy.AssertCalled(t, "Search", mock.AnythingOfType("string"))
}

// ─── Success tests (200) ──────────────────────────────────────────────────────

// TestSearchHandler_Success verifies that a valid query returns 200 with results.
// Validates: Requirements 3.1, 3.2
func TestSearchHandler_Success(t *testing.T) {
	posterURL := "https://example.com/poster.jpg"
	results := []services.SearchResult{
		{ImdbID: "tt1234567", Title: "Inception", Type: "movie", PosterURL: &posterURL},
		{ImdbID: "tt9876543", Title: "Breaking Bad", Type: "series", PosterURL: nil},
	}

	proxy := new(mockIMDbProxy)
	proxy.On("Search", "inception").Return(results, nil)
	r := newSearchRouter(proxy)

	w := makeSearchRequest(r, "inception")

	assert.Equal(t, http.StatusOK, w.Code)

	var resp []services.SearchResult
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp, 2)

	assert.Equal(t, "tt1234567", resp[0].ImdbID)
	assert.Equal(t, "Inception", resp[0].Title)
	assert.Equal(t, "movie", resp[0].Type)
	require.NotNil(t, resp[0].PosterURL)
	assert.Equal(t, posterURL, *resp[0].PosterURL)

	assert.Equal(t, "tt9876543", resp[1].ImdbID)
	assert.Nil(t, resp[1].PosterURL)

	proxy.AssertExpectations(t)
}

// TestSearchHandler_EmptyResults verifies that a valid query with no results returns 200 with [].
// Validates: Requirements 3.1
func TestSearchHandler_EmptyResults(t *testing.T) {
	proxy := new(mockIMDbProxy)
	proxy.On("Search", "xyznotfound").Return([]services.SearchResult{}, nil)
	r := newSearchRouter(proxy)

	w := makeSearchRequest(r, "xyznotfound")

	assert.Equal(t, http.StatusOK, w.Code)

	var resp []services.SearchResult
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Empty(t, resp)

	proxy.AssertExpectations(t)
}

// ─── Upstream error tests (502) ───────────────────────────────────────────────

// TestSearchHandler_OMDbError verifies that an upstream OMDb error returns 502.
// Validates: Requirements 3.5
func TestSearchHandler_OMDbError(t *testing.T) {
	proxy := new(mockIMDbProxy)
	proxy.On("Search", "test").Return(nil, services.ErrUpstream)
	r := newSearchRouter(proxy)

	w := makeSearchRequest(r, "test")

	assert.Equal(t, http.StatusBadGateway, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["error"])

	proxy.AssertExpectations(t)
}

// TestSearchHandler_UnexpectedError verifies that an unexpected service error returns 500.
func TestSearchHandler_UnexpectedError(t *testing.T) {
	proxy := new(mockIMDbProxy)
	proxy.On("Search", "test").Return(nil, errors.New("unexpected internal error"))
	r := newSearchRouter(proxy)

	w := makeSearchRequest(r, "test")

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["error"])

	proxy.AssertExpectations(t)
}

// ─── API Key exposure tests ───────────────────────────────────────────────────

// TestSearchHandler_APIKeyNotInSuccessResponse verifies that the API key does not
// appear in a successful 200 response body or headers.
// Validates: Requirements 3.6
func TestSearchHandler_APIKeyNotInSuccessResponse(t *testing.T) {
	const secretKey = "super-secret-omdb-key-12345"
	posterURL := "https://example.com/poster.jpg"
	results := []services.SearchResult{
		{ImdbID: "tt1234567", Title: "Test Movie", Type: "movie", PosterURL: &posterURL},
	}

	proxy := new(mockIMDbProxy)
	proxy.On("Search", "test").Return(results, nil)
	r := newSearchRouter(proxy)

	// Simulate a request that might carry the key (it shouldn't appear in the response).
	req := httptest.NewRequest(http.MethodGet, "/search?q=test&apikey="+secretKey, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify the key is not in the response body.
	assert.False(t, strings.Contains(w.Body.String(), secretKey),
		"API key must not appear in the response body")

	// Verify the key is not in any response header.
	for headerName, headerValues := range w.Header() {
		for _, v := range headerValues {
			assert.False(t, strings.Contains(v, secretKey),
				"API key must not appear in response header %s", headerName)
		}
	}

	proxy.AssertExpectations(t)
}

// TestSearchHandler_APIKeyNotInErrorResponse verifies that the API key does not
// appear in a 400 error response body or headers.
// Validates: Requirements 3.6
func TestSearchHandler_APIKeyNotInErrorResponse(t *testing.T) {
	const secretKey = "super-secret-omdb-key-12345"
	proxy := new(mockIMDbProxy)
	r := newSearchRouter(proxy)

	// Empty query → 400, key should not leak.
	req := httptest.NewRequest(http.MethodGet, "/search?q=&apikey="+secretKey, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	assert.False(t, strings.Contains(w.Body.String(), secretKey),
		"API key must not appear in the 400 response body")

	for headerName, headerValues := range w.Header() {
		for _, v := range headerValues {
			assert.False(t, strings.Contains(v, secretKey),
				"API key must not appear in response header %s", headerName)
		}
	}
}

// TestSearchHandler_APIKeyNotIn502Response verifies that the API key does not
// appear in a 502 error response body or headers.
// Validates: Requirements 3.6
func TestSearchHandler_APIKeyNotIn502Response(t *testing.T) {
	const secretKey = "super-secret-omdb-key-12345"
	proxy := new(mockIMDbProxy)
	proxy.On("Search", "test").Return(nil, services.ErrUpstream)
	r := newSearchRouter(proxy)

	req := httptest.NewRequest(http.MethodGet, "/search?q=test&apikey="+secretKey, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadGateway, w.Code)

	assert.False(t, strings.Contains(w.Body.String(), secretKey),
		"API key must not appear in the 502 response body")

	for headerName, headerValues := range w.Header() {
		for _, v := range headerValues {
			assert.False(t, strings.Contains(v, secretKey),
				"API key must not appear in response header %s", headerName)
		}
	}

	proxy.AssertExpectations(t)
}
