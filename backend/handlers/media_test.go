package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/repositories"
	"github.com/maurovilarino/tvselector/backend/repositories/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// newTestContext creates a Gin context with a ResponseRecorder and sets userID.
func newTestContext(method, path string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, path, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("userID", uint(1))
	return c, w
}

// ─────────────────────────────────────────────
// CreateMediaHandler tests
// ─────────────────────────────────────────────

// TestCreateMedia_201 verifies that a valid request creates the item and returns 201.
// Validates: Requirements 4.1
func TestCreateMedia_201(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("Create", mock.AnythingOfType("*models.MediaItem")).
		Return(nil).
		Run(func(args mock.Arguments) {
			item := args.Get(0).(*models.MediaItem)
			item.ID = 1
		})

	body, _ := json.Marshal(map[string]interface{}{
		"id_imdb": "tt1234567",
		"titulo":  "Inception",
		"tipo":    "movie",
	})
	c, w := newTestContext(http.MethodPost, "/media", body)

	CreateMediaHandler(repo)(c)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp models.MediaItem
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "tt1234567", resp.ImdbID)
	assert.Equal(t, "pendiente", resp.Status)
	assert.Nil(t, resp.Rating)
	repo.AssertExpectations(t)
}

// TestCreateMedia_409_DuplicateImdb verifies that a duplicate id_imdb returns 409.
// Validates: Requirements 4.2
func TestCreateMedia_409_DuplicateImdb(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("Create", mock.AnythingOfType("*models.MediaItem")).
		Return(repositories.ErrDuplicateImdb)

	body, _ := json.Marshal(map[string]interface{}{
		"id_imdb": "tt1234567",
		"titulo":  "Inception",
		"tipo":    "movie",
	})
	c, w := newTestContext(http.MethodPost, "/media", body)

	CreateMediaHandler(repo)(c)

	assert.Equal(t, http.StatusConflict, w.Code)
	repo.AssertExpectations(t)
}

// TestCreateMedia_422_MissingFields verifies that missing required fields return 422.
// Validates: Requirements 4.1
func TestCreateMedia_422_MissingFields(t *testing.T) {
	repo := new(mocks.MockMediaRepository)

	// Missing "titulo" and "tipo"
	body, _ := json.Marshal(map[string]interface{}{
		"id_imdb": "tt1234567",
	})
	c, w := newTestContext(http.MethodPost, "/media", body)

	CreateMediaHandler(repo)(c)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	repo.AssertNotCalled(t, "Create")
}

// TestCreateMedia_422_InvalidTipo verifies that an invalid tipo value returns 422.
// Validates: Requirements 4.1
func TestCreateMedia_422_InvalidTipo(t *testing.T) {
	repo := new(mocks.MockMediaRepository)

	body, _ := json.Marshal(map[string]interface{}{
		"id_imdb": "tt1234567",
		"titulo":  "Inception",
		"tipo":    "documentary", // invalid: must be movie or series
	})
	c, w := newTestContext(http.MethodPost, "/media", body)

	CreateMediaHandler(repo)(c)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	repo.AssertNotCalled(t, "Create")
}

// ─────────────────────────────────────────────
// ListMediaHandler tests
// ─────────────────────────────────────────────

// TestListMedia_200_WithItems verifies that existing items are returned with 200.
// Validates: Requirements 4.4
func TestListMedia_200_WithItems(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	items := []models.MediaItem{
		{ImdbID: "tt1111111", Titulo: "Movie A", Tipo: "movie", Status: "pendiente"},
		{ImdbID: "tt2222222", Titulo: "Series B", Tipo: "series", Status: "visto"},
	}
	repo.On("FindAllByUserID", uint(1)).Return(items, nil)

	c, w := newTestContext(http.MethodGet, "/media", nil)

	ListMediaHandler(repo)(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp []models.MediaItem
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Len(t, resp, 2)
	repo.AssertExpectations(t)
}

// TestListMedia_200_EmptyList verifies that an empty list returns 200 with [] (not null).
// Validates: Requirements 4.4
func TestListMedia_200_EmptyList(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("FindAllByUserID", uint(1)).Return([]models.MediaItem{}, nil)

	c, w := newTestContext(http.MethodGet, "/media", nil)

	ListMediaHandler(repo)(c)

	assert.Equal(t, http.StatusOK, w.Code)
	// Body must be "[]", not "null"
	assert.Equal(t, "[]", w.Body.String())
	repo.AssertExpectations(t)
}

// TestListMedia_200_NilRepoResult verifies that a nil slice from the repo returns [] (not null).
// Validates: Requirements 4.4
func TestListMedia_200_NilRepoResult(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("FindAllByUserID", uint(1)).Return(nil, nil)

	c, w := newTestContext(http.MethodGet, "/media", nil)

	ListMediaHandler(repo)(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "[]", w.Body.String())
	repo.AssertExpectations(t)
}

// ─────────────────────────────────────────────
// PatchMediaHandler tests
// ─────────────────────────────────────────────

// newPatchContext creates a Gin context with the :id param set.
func newPatchContext(id string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	c, w := newTestContext(http.MethodPatch, "/media/"+id, body)
	c.Params = gin.Params{{Key: "id", Value: id}}
	return c, w
}

// TestPatchMedia_200_ValidStatus verifies that patching with a valid status returns 200.
// Validates: Requirements 4.5, 4.7
func TestPatchMedia_200_ValidStatus(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	existing := &models.MediaItem{
		ImdbID: "tt1234567",
		Titulo: "Inception",
		Tipo:   "movie",
		Status: "pendiente",
	}
	existing.ID = 1
	existing.UserID = 1

	repo.On("FindByIDAndUserID", uint(1), uint(1)).Return(existing, nil)
	repo.On("Update", mock.AnythingOfType("*models.MediaItem")).Return(nil)

	body, _ := json.Marshal(map[string]interface{}{
		"status": "visto",
	})
	c, w := newPatchContext("1", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.MediaItem
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "visto", resp.Status)
	repo.AssertExpectations(t)
}

// TestPatchMedia_200_ValidRating verifies that patching with a valid rating returns 200.
// Validates: Requirements 4.5, 4.7
func TestPatchMedia_200_ValidRating(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	existing := &models.MediaItem{
		ImdbID: "tt1234567",
		Titulo: "Inception",
		Tipo:   "movie",
		Status: "pendiente",
	}
	existing.ID = 1
	existing.UserID = 1

	repo.On("FindByIDAndUserID", uint(1), uint(1)).Return(existing, nil)
	repo.On("Update", mock.AnythingOfType("*models.MediaItem")).Return(nil)

	rating := 4
	body, _ := json.Marshal(map[string]interface{}{
		"rating": rating,
	})
	c, w := newPatchContext("1", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.MediaItem
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.NotNil(t, resp.Rating)
	assert.Equal(t, rating, *resp.Rating)
	repo.AssertExpectations(t)
}

// TestPatchMedia_422_InvalidStatus verifies that an invalid status value returns 422.
// Validates: Requirements 4.6, 4.8
func TestPatchMedia_422_InvalidStatus(t *testing.T) {
	repo := new(mocks.MockMediaRepository)

	body, _ := json.Marshal(map[string]interface{}{
		"status": "watching", // invalid
	})
	c, w := newPatchContext("1", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	repo.AssertNotCalled(t, "FindByIDAndUserID")
}

// TestPatchMedia_422_RatingOutOfRange verifies that a rating outside [1,5] returns 422.
// Validates: Requirements 4.6, 4.8
func TestPatchMedia_422_RatingOutOfRange(t *testing.T) {
	repo := new(mocks.MockMediaRepository)

	body, _ := json.Marshal(map[string]interface{}{
		"rating": 6, // out of range
	})
	c, w := newPatchContext("1", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	repo.AssertNotCalled(t, "FindByIDAndUserID")
}

// TestPatchMedia_422_RatingZero verifies that rating=0 (below min=1) returns 422.
// Validates: Requirements 4.6, 4.8
func TestPatchMedia_422_RatingZero(t *testing.T) {
	repo := new(mocks.MockMediaRepository)

	body, _ := json.Marshal(map[string]interface{}{
		"rating": 0,
	})
	c, w := newPatchContext("1", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	repo.AssertNotCalled(t, "FindByIDAndUserID")
}

// ─────────────────────────────────────────────
// DeleteMediaHandler tests
// ─────────────────────────────────────────────

// newDeleteContext creates a Gin context with the :id param set for DELETE.
func newDeleteContext(id string) (*gin.Context, *httptest.ResponseRecorder) {
	c, w := newTestContext(http.MethodDelete, "/media/"+id, nil)
	c.Params = gin.Params{{Key: "id", Value: id}}
	return c, w
}

// newDeleteRouter creates a minimal Gin engine with DeleteMediaHandler and userID pre-set.
func newDeleteRouter(repo *mocks.MockMediaRepository) *gin.Engine {
	r := gin.New()
	r.DELETE("/media/:id", func(c *gin.Context) {
		c.Set("userID", uint(1))
		DeleteMediaHandler(repo)(c)
	})
	return r
}

// TestDeleteMedia_204_Success verifies that deleting an owned item returns 204.
// Validates: Requirements 4.9, 4.10
func TestDeleteMedia_204_Success(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	existing := &models.MediaItem{
		ImdbID: "tt1234567",
		Titulo: "Inception",
		Tipo:   "movie",
		Status: "pendiente",
	}
	existing.ID = 1
	existing.UserID = 1

	repo.On("FindByIDAndUserID", uint(1), uint(1)).Return(existing, nil)
	repo.On("Delete", uint(1), uint(1)).Return(nil)

	r := newDeleteRouter(repo)
	req := httptest.NewRequest(http.MethodDelete, "/media/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, w.Body.String())
	repo.AssertExpectations(t)
}

// TestDeleteMedia_404_NotFound verifies that deleting a non-existent item returns 404.
// Validates: Requirements 4.10
func TestDeleteMedia_404_NotFound(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("FindByIDAndUserID", uint(99), uint(1)).Return(nil, repositories.ErrNotFound)

	r := newDeleteRouter(repo)
	req := httptest.NewRequest(http.MethodDelete, "/media/99", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	repo.AssertExpectations(t)
}

// TestDeleteMedia_403_OtherUser verifies that deleting another user's item returns 403.
// Validates: Requirements 4.11
func TestDeleteMedia_403_OtherUser(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	// The item exists but belongs to a different user — repo returns ErrForbidden.
	repo.On("FindByIDAndUserID", uint(5), uint(1)).Return(nil, repositories.ErrForbidden)

	r := newDeleteRouter(repo)
	req := httptest.NewRequest(http.MethodDelete, "/media/5", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	repo.AssertExpectations(t)
}

// TestPatchMedia_404_NotFound verifies that patching a non-existent item returns 404.
// Validates: Requirements 4.10
func TestPatchMedia_404_NotFound(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("FindByIDAndUserID", uint(99), uint(1)).Return(nil, repositories.ErrNotFound)

	body, _ := json.Marshal(map[string]interface{}{
		"status": "visto",
	})
	c, w := newPatchContext("99", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
	repo.AssertExpectations(t)
}

// TestPatchMedia_403_OtherUser verifies that patching another user's item returns 403.
// Validates: Requirements 4.11
func TestPatchMedia_403_OtherUser(t *testing.T) {
	repo := new(mocks.MockMediaRepository)
	repo.On("FindByIDAndUserID", uint(5), uint(1)).Return(nil, repositories.ErrForbidden)

	body, _ := json.Marshal(map[string]interface{}{
		"status": "visto",
	})
	c, w := newPatchContext("5", body)

	PatchMediaHandler(repo)(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	repo.AssertExpectations(t)
}
