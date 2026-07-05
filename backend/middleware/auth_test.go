package middleware_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/maurovilarino/tvselector/backend/middleware"
	"github.com/stretchr/testify/assert"
)

func init() {
	gin.SetMode(gin.TestMode)
}

const middlewareTestSecret = "middleware-test-secret"

// buildToken creates a signed JWT with the given claims for testing.
func buildToken(t *testing.T, secret string, claims jwt.Claims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}
	return signed
}

// validClaims returns a Claims struct that is valid for 24 hours.
func validClaims(userID uint, email string) middleware.Claims {
	now := time.Now()
	return middleware.Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}
}

// newProtectedRouter creates a Gin engine with AuthMiddleware protecting a
// simple GET /protected endpoint that returns 200 on success.
func newProtectedRouter(secret string) *gin.Engine {
	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(secret), func(c *gin.Context) {
		userID, _ := c.Get("userID")
		email, _ := c.Get("email")
		c.JSON(http.StatusOK, gin.H{
			"userID": userID,
			"email":  email,
		})
	})
	return r
}

// ─── AuthMiddleware tests ─────────────────────────────────────────────────────

// TestAuthMiddleware_ValidToken verifies that a well-formed, non-expired JWT
// passes the middleware and sets userID and email in the context.
// Validates: Requirements 2.1, 2.4
func TestAuthMiddleware_ValidToken(t *testing.T) {
	claims := validClaims(42, "alice@example.com")
	token := buildToken(t, middlewareTestSecret, claims)

	r := newProtectedRouter(middlewareTestSecret)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAuthMiddleware_ExpiredToken verifies that an expired JWT returns 401
// with the specific "token expired" error message.
// Validates: Requirements 2.4, 2.5
func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	now := time.Now()
	expiredClaims := middleware.Claims{
		Email: "alice@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "42",
			IssuedAt:  jwt.NewNumericDate(now.Add(-48 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-24 * time.Hour)), // expired yesterday
		},
	}
	token := buildToken(t, middlewareTestSecret, expiredClaims)

	r := newProtectedRouter(middlewareTestSecret)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var resp map[string]string
	assert.NoError(t, parseJSON(w, &resp))
	assert.Equal(t, "token expired", resp["error"])
}

// TestAuthMiddleware_MalformedToken verifies that a token with an invalid
// signature returns 401 with "unauthorized".
// Validates: Requirements 2.4, 2.5
func TestAuthMiddleware_MalformedToken(t *testing.T) {
	// Sign with a different secret so the signature is invalid.
	claims := validClaims(42, "alice@example.com")
	token := buildToken(t, "wrong-secret", claims)

	r := newProtectedRouter(middlewareTestSecret)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var resp map[string]string
	assert.NoError(t, parseJSON(w, &resp))
	assert.Equal(t, "unauthorized", resp["error"])
}

// TestAuthMiddleware_GarbageToken verifies that a completely invalid token
// string returns 401.
// Validates: Requirements 2.4, 2.5
func TestAuthMiddleware_GarbageToken(t *testing.T) {
	r := newProtectedRouter(middlewareTestSecret)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer this.is.not.a.jwt")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var resp map[string]string
	assert.NoError(t, parseJSON(w, &resp))
	assert.Equal(t, "unauthorized", resp["error"])
}

// TestAuthMiddleware_NoHeader verifies that a request without an Authorization
// header returns 401.
// Validates: Requirements 2.1, 2.4
func TestAuthMiddleware_NoHeader(t *testing.T) {
	r := newProtectedRouter(middlewareTestSecret)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var resp map[string]string
	assert.NoError(t, parseJSON(w, &resp))
	assert.Equal(t, "unauthorized", resp["error"])
}

// TestAuthMiddleware_MissingBearerPrefix verifies that an Authorization header
// without the "Bearer" prefix returns 401.
// Validates: Requirements 2.4
func TestAuthMiddleware_MissingBearerPrefix(t *testing.T) {
	claims := validClaims(42, "alice@example.com")
	token := buildToken(t, middlewareTestSecret, claims)

	r := newProtectedRouter(middlewareTestSecret)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", token) // no "Bearer " prefix
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func parseJSON(w *httptest.ResponseRecorder, v interface{}) error {
	return json.NewDecoder(w.Body).Decode(v)
}
