package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/maurovilarino/tvselector/backend/handlers"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/repositories"
	"github.com/maurovilarino/tvselector/backend/repositories/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// newRouter creates a minimal Gin engine with the given handler registered.
func newRouter(method, path string, handler gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Handle(method, path, handler)
	return r
}

// ─── RegisterHandler tests ────────────────────────────────────────────────────

// TestRegisterHandler_Success verifies that a valid registration returns 201
// with the user's email in the response body.
// Validates: Requirements 1.1
func TestRegisterHandler_Success(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockRepo.On("Create", mock.AnythingOfType("*models.User")).Return(nil)

	r := newRouter(http.MethodPost, "/register", handlers.RegisterHandler(mockRepo, bcrypt.MinCost))

	body, _ := json.Marshal(map[string]string{
		"email":    "alice@example.com",
		"password": "securepassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "alice@example.com", resp["email"])

	mockRepo.AssertExpectations(t)
}

// TestRegisterHandler_DuplicateEmail verifies that registering an already-used
// email returns 409 Conflict.
// Validates: Requirements 1.2
func TestRegisterHandler_DuplicateEmail(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockRepo.On("Create", mock.AnythingOfType("*models.User")).Return(repositories.ErrDuplicateEmail)

	r := newRouter(http.MethodPost, "/register", handlers.RegisterHandler(mockRepo, bcrypt.MinCost))

	body, _ := json.Marshal(map[string]string{
		"email":    "duplicate@example.com",
		"password": "securepassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Contains(t, resp["error"], "email already registered")

	mockRepo.AssertExpectations(t)
}

// TestRegisterHandler_InvalidEmail verifies that a malformed email returns 422.
// Validates: Requirements 1.3
func TestRegisterHandler_InvalidEmail(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)

	r := newRouter(http.MethodPost, "/register", handlers.RegisterHandler(mockRepo, bcrypt.MinCost))

	body, _ := json.Marshal(map[string]string{
		"email":    "not-an-email",
		"password": "securepassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
}

// TestRegisterHandler_PasswordTooShort verifies that a password shorter than 8
// characters returns 422.
// Validates: Requirements 1.3
func TestRegisterHandler_PasswordTooShort(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)

	r := newRouter(http.MethodPost, "/register", handlers.RegisterHandler(mockRepo, bcrypt.MinCost))

	body, _ := json.Marshal(map[string]string{
		"email":    "alice@example.com",
		"password": "short",
	})
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
}

// TestRegisterHandler_MissingFields verifies that an empty body returns 422.
// Validates: Requirements 1.3
func TestRegisterHandler_MissingFields(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)

	r := newRouter(http.MethodPost, "/register", handlers.RegisterHandler(mockRepo, bcrypt.MinCost))

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
}

// ─── LoginHandler tests ───────────────────────────────────────────────────────

const testJWTSecret = "test-secret-key-for-unit-tests"

// TestLoginHandler_Success verifies that valid credentials return 200 with a JWT.
// Validates: Requirements 1.4, 1.5
func TestLoginHandler_Success(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.MinCost)

	mockRepo := new(mocks.MockUserRepository)
	mockRepo.On("FindByEmail", "alice@example.com").Return(&models.User{
		Email:    "alice@example.com",
		Password: string(hash),
	}, nil)

	r := newRouter(http.MethodPost, "/login", handlers.LoginHandler(mockRepo, testJWTSecret))

	body, _ := json.Marshal(map[string]string{
		"email":    "alice@example.com",
		"password": "correctpassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.NotEmpty(t, resp["token"])

	mockRepo.AssertExpectations(t)
}

// TestLoginHandler_WrongPassword verifies that an incorrect password returns 401
// without revealing which field is wrong.
// Validates: Requirements 1.6
func TestLoginHandler_WrongPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.MinCost)

	mockRepo := new(mocks.MockUserRepository)
	mockRepo.On("FindByEmail", "alice@example.com").Return(&models.User{
		Email:    "alice@example.com",
		Password: string(hash),
	}, nil)

	r := newRouter(http.MethodPost, "/login", handlers.LoginHandler(mockRepo, testJWTSecret))

	body, _ := json.Marshal(map[string]string{
		"email":    "alice@example.com",
		"password": "wrongpassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	// The error message must not reveal which field is wrong.
	assert.Equal(t, "invalid credentials", resp["error"])

	mockRepo.AssertExpectations(t)
}

// TestLoginHandler_UserNotFound verifies that a non-existent email returns 401
// with the same generic message as a wrong password.
// Validates: Requirements 1.6
func TestLoginHandler_UserNotFound(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	mockRepo.On("FindByEmail", "ghost@example.com").Return(nil, repositories.ErrNotFound)

	r := newRouter(http.MethodPost, "/login", handlers.LoginHandler(mockRepo, testJWTSecret))

	body, _ := json.Marshal(map[string]string{
		"email":    "ghost@example.com",
		"password": "anypassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "invalid credentials", resp["error"])

	mockRepo.AssertExpectations(t)
}

// TestLoginHandler_ValidationFailure verifies that a missing email field returns 422.
// Validates: Requirements 1.3
func TestLoginHandler_ValidationFailure(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)

	r := newRouter(http.MethodPost, "/login", handlers.LoginHandler(mockRepo, testJWTSecret))

	body, _ := json.Marshal(map[string]string{
		"password": "somepassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	mockRepo.AssertNotCalled(t, "FindByEmail", mock.Anything)
}
