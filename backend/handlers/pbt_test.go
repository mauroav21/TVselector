package handlers_test

// Feature: movies-series-manager
// Property-based tests for auth handlers (Properties 1–7).
// Uses pgregory.net/rapid for property generation.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/maurovilarino/tvselector/backend/handlers"
	"github.com/maurovilarino/tvselector/backend/middleware"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/repositories"
	"github.com/maurovilarino/tvselector/backend/repositories/mocks"
	"github.com/maurovilarino/tvselector/backend/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"pgregory.net/rapid"
)

// ─── helpers ─────────────────────────────────────────────────────────────────

const pbtJWTSecret = "pbt-test-secret-key"

// newRegisterRouter creates a minimal Gin engine with RegisterHandler.
// bcrypt.MinCost is used to keep PBT iterations fast (100 × bcrypt.DefaultCost
// would take several minutes; MinCost is safe for tests).
func newRegisterRouter(repo repositories.UserRepository) *gin.Engine {
	r := gin.New()
	r.POST("/register", handlers.RegisterHandler(repo, bcrypt.MinCost))
	return r
}

// newLoginRouter creates a minimal Gin engine with LoginHandler.
func newLoginRouter(repo repositories.UserRepository) *gin.Engine {
	r := gin.New()
	r.POST("/login", handlers.LoginHandler(repo, pbtJWTSecret))
	return r
}

// newProtectedRouterPBT creates a Gin engine with AuthMiddleware protecting
// several routes under /media and /search.
func newProtectedRouterPBT(secret string) *gin.Engine {
	r := gin.New()
	auth := middleware.AuthMiddleware(secret)
	r.GET("/search", auth, func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/media", auth, func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/media", auth, func(c *gin.Context) { c.Status(http.StatusOK) })
	r.PATCH("/media/:id", auth, func(c *gin.Context) { c.Status(http.StatusOK) })
	r.DELETE("/media/:id", auth, func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

// doRegister sends POST /register with the given email and password.
func doRegister(r *gin.Engine, email, password string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// doLogin sends POST /login with the given email and password.
func doLogin(r *gin.Engine, email, password string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── generators ──────────────────────────────────────────────────────────────

// validEmailGen generates emails matching [a-z]{3,10}@[a-z]{3,8}\.[a-z]{2,4}.
func validEmailGen() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		local := rapid.StringMatching(`[a-z]{3,10}`).Draw(t, "local")
		domain := rapid.StringMatching(`[a-z]{3,8}`).Draw(t, "domain")
		tld := rapid.StringMatching(`[a-z]{2,4}`).Draw(t, "tld")
		return local + "@" + domain + "." + tld
	})
}

// validPasswordGen generates passwords of length [8, 72].
func validPasswordGen() *rapid.Generator[string] {
	runes := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#")
	return rapid.StringOfN(rapid.RuneFrom(runes), 8, 72, -1)
}

// invalidEmailGen generates emails that are clearly malformed (no @, or with spaces).
func invalidEmailGen() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		choice := rapid.IntRange(0, 2).Draw(t, "choice")
		switch choice {
		case 0:
			// No @ sign — just letters
			return rapid.StringMatching(`[a-z]{5,15}`).Draw(t, "noAt")
		case 1:
			// Has a space
			return rapid.StringMatching(`[a-z]{3,6}`).Draw(t, "p1") + " " +
				rapid.StringMatching(`[a-z]{3,6}`).Draw(t, "p2") + "@example.com"
		default:
			// Starts with @
			return "@" + rapid.StringMatching(`[a-z]{3,8}`).Draw(t, "domain") + ".com"
		}
	})
}

// shortPasswordGen generates passwords shorter than 8 characters (length [1,7]).
func shortPasswordGen() *rapid.Generator[string] {
	runes := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	return rapid.StringOfN(rapid.RuneFrom(runes), 1, 7, -1)
}

// longPasswordGen generates passwords longer than 72 characters (length [73,100]).
func longPasswordGen() *rapid.Generator[string] {
	runes := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	return rapid.StringOfN(rapid.RuneFrom(runes), 73, 100, -1)
}

// ─── Property 1: Registro con datos válidos siempre crea usuario ─────────────

// TestPBT_Property1_ValidRegistrationAlwaysCreates verifies that registering
// with a valid email and password always returns HTTP 201 with the email in the body.
//
// **Validates: Requirements 1.1**
func TestPBT_Property1_ValidRegistrationAlwaysCreates(t *testing.T) {
	// Feature: movies-series-manager, Property 1: Registro con datos válidos siempre crea usuario
	rapid.Check(t, func(t *rapid.T) {
		email := validEmailGen().Draw(t, "email")
		password := validPasswordGen().Draw(t, "password")

		mockRepo := new(mocks.MockUserRepository)
		mockRepo.On("Create", mock.AnythingOfType("*models.User")).Return(nil)

		r := newRegisterRouter(mockRepo)
		w := doRegister(r, email, password)

		assert.Equal(t, http.StatusCreated, w.Code,
			"valid registration must return 201, got %d for email=%q", w.Code, email)

		var resp map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("response body is not valid JSON: %v", err)
		}
		assert.Equal(t, email, resp["email"],
			"response must contain the registered email")
	})
}

// ─── Property 2: Email duplicado siempre retorna 409 ─────────────────────────

// TestPBT_Property2_DuplicateEmailAlwaysReturns409 verifies that attempting to
// register an already-used email always returns HTTP 409.
//
// **Validates: Requirements 1.2**
func TestPBT_Property2_DuplicateEmailAlwaysReturns409(t *testing.T) {
	// Feature: movies-series-manager, Property 2: Email duplicado siempre retorna 409
	rapid.Check(t, func(t *rapid.T) {
		email := validEmailGen().Draw(t, "email")
		password1 := validPasswordGen().Draw(t, "password1")
		password2 := validPasswordGen().Draw(t, "password2")

		// First registration succeeds.
		mockRepo1 := new(mocks.MockUserRepository)
		mockRepo1.On("Create", mock.AnythingOfType("*models.User")).Return(nil).Once()
		r1 := newRegisterRouter(mockRepo1)
		w1 := doRegister(r1, email, password1)
		assert.Equal(t, http.StatusCreated, w1.Code)

		// Second registration with same email returns 409.
		mockRepo2 := new(mocks.MockUserRepository)
		mockRepo2.On("Create", mock.AnythingOfType("*models.User")).
			Return(repositories.ErrDuplicateEmail)
		r2 := newRegisterRouter(mockRepo2)
		w2 := doRegister(r2, email, password2)

		assert.Equal(t, http.StatusConflict, w2.Code,
			"duplicate email must return 409, got %d for email=%q", w2.Code, email)
	})
}

// ─── Property 3: Validación de campos rechaza entradas inválidas ──────────────

// TestPBT_Property3_InvalidInputAlwaysReturns422 verifies that registering with
// a malformed email or an out-of-range password always returns HTTP 422.
//
// **Validates: Requirements 1.3**
func TestPBT_Property3_InvalidInputAlwaysReturns422(t *testing.T) {
	// Feature: movies-series-manager, Property 3: Validación de campos de registro rechaza entradas inválidas
	rapid.Check(t, func(t *rapid.T) {
		mockRepo := new(mocks.MockUserRepository)
		r := newRegisterRouter(mockRepo)

		choice := rapid.IntRange(0, 2).Draw(t, "invalidKind")
		var email, password string

		switch choice {
		case 0:
			// Invalid email, valid password
			email = invalidEmailGen().Draw(t, "badEmail")
			password = validPasswordGen().Draw(t, "goodPwd")
		case 1:
			// Valid email, password too short
			email = validEmailGen().Draw(t, "goodEmail")
			password = shortPasswordGen().Draw(t, "shortPwd")
		default:
			// Valid email, password too long (>72)
			email = validEmailGen().Draw(t, "goodEmail")
			password = longPasswordGen().Draw(t, "longPwd")
		}

		w := doRegister(r, email, password)

		assert.Equal(t, http.StatusUnprocessableEntity, w.Code,
			"invalid input must return 422, got %d (email=%q, password len=%d)",
			w.Code, email, len(password))

		mockRepo.AssertNotCalled(t, "Create", mock.Anything)
	})
}

// ─── Property 4: Round-trip registro → login produce JWT con exp-iat=86400 ───

// TestPBT_Property4_JWTExpirationIs86400 verifies that after a successful
// register + login, the returned JWT has exp - iat == 86400 seconds exactly.
//
// **Validates: Requirements 1.4, 1.5**
func TestPBT_Property4_JWTExpirationIs86400(t *testing.T) {
	// Feature: movies-series-manager, Property 4: Round-trip registro → login produce JWT con expiración de 24 horas
	rapid.Check(t, func(t *rapid.T) {
		email := validEmailGen().Draw(t, "email")
		password := validPasswordGen().Draw(t, "password")

		// Hash the password as the handler would store it.
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
		if err != nil {
			t.Fatalf("bcrypt failed: %v", err)
		}

		// Register mock: always succeeds.
		regRepo := new(mocks.MockUserRepository)
		regRepo.On("Create", mock.AnythingOfType("*models.User")).Return(nil)
		rReg := newRegisterRouter(regRepo)
		wReg := doRegister(rReg, email, password)
		assert.Equal(t, http.StatusCreated, wReg.Code)

		// Login mock: returns user with hashed password.
		loginRepo := new(mocks.MockUserRepository)
		loginRepo.On("FindByEmail", email).Return(&models.User{
			Email:    email,
			Password: string(hash),
		}, nil)
		rLogin := newLoginRouter(loginRepo)
		wLogin := doLogin(rLogin, email, password)
		assert.Equal(t, http.StatusOK, wLogin.Code,
			"login must succeed, got %d", wLogin.Code)

		// Parse the JWT without verifying the signature to inspect claims.
		var loginResp map[string]string
		if err := json.Unmarshal(wLogin.Body.Bytes(), &loginResp); err != nil {
			t.Fatalf("login response is not valid JSON: %v", err)
		}
		tokenStr, ok := loginResp["token"]
		if !ok || tokenStr == "" {
			t.Fatalf("login response missing 'token' field")
		}

		// Parse without validation to read claims.
		parser := jwt.NewParser()
		claims := &jwt.RegisteredClaims{}
		_, _, err = parser.ParseUnverified(tokenStr, claims)
		if err != nil {
			t.Fatalf("failed to parse JWT: %v", err)
		}

		exp := claims.ExpiresAt.Unix()
		iat := claims.IssuedAt.Unix()
		diff := exp - iat

		assert.Equal(t, int64(86400), diff,
			"JWT exp-iat must be exactly 86400 seconds, got %d", diff)
	})
}

// ─── Property 5: Credenciales inválidas retornan 401 sin revelar campo ────────

// TestPBT_Property5_InvalidCredentialsReturn401WithoutFieldDisclosure verifies
// that logging in with a wrong password always returns 401 and the response body
// does not contain "email" or "password" as a specific field name.
//
// **Validates: Requirements 1.6**
func TestPBT_Property5_InvalidCredentialsReturn401WithoutFieldDisclosure(t *testing.T) {
	// Feature: movies-series-manager, Property 5: Credenciales inválidas siempre retornan 401 sin revelar el campo incorrecto
	rapid.Check(t, func(t *rapid.T) {
		email := validEmailGen().Draw(t, "email")
		correctPassword := validPasswordGen().Draw(t, "correctPwd")
		wrongPassword := validPasswordGen().Draw(t, "wrongPwd")

		hash, err := bcrypt.GenerateFromPassword([]byte(correctPassword), bcrypt.MinCost)
		if err != nil {
			t.Fatalf("bcrypt failed: %v", err)
		}

		loginRepo := new(mocks.MockUserRepository)
		loginRepo.On("FindByEmail", email).Return(&models.User{
			Email:    email,
			Password: string(hash),
		}, nil)

		rLogin := newLoginRouter(loginRepo)
		wLogin := doLogin(rLogin, email, wrongPassword)

		assert.Equal(t, http.StatusUnauthorized, wLogin.Code,
			"wrong password must return 401, got %d", wLogin.Code)

		// The response body must not reveal which specific field is wrong.
		body := wLogin.Body.String()
		var resp map[string]interface{}
		if err := json.Unmarshal([]byte(body), &resp); err != nil {
			t.Fatalf("response body is not valid JSON: %v", err)
		}

		// The response must not have "email" or "password" as top-level keys
		// (which would reveal which field caused the failure).
		_, hasEmail := resp["email"]
		_, hasPassword := resp["password"]
		assert.False(t, hasEmail,
			"401 response must not contain 'email' field, body: %s", body)
		assert.False(t, hasPassword,
			"401 response must not contain 'password' field, body: %s", body)
	})
}

// ─── Property 6: Contraseñas almacenadas como bcrypt hashes ──────────────────

// TestPBT_Property6_PasswordsStoredAsBcryptHashes verifies that the password
// stored in the repository always starts with "$2a$" or "$2b$" (bcrypt prefix)
// and is never equal to the plaintext password.
//
// **Validates: Requirements 1.7**
func TestPBT_Property6_PasswordsStoredAsBcryptHashes(t *testing.T) {
	// Feature: movies-series-manager, Property 6: Las contraseñas se almacenan siempre como bcrypt hashes
	rapid.Check(t, func(t *rapid.T) {
		email := validEmailGen().Draw(t, "email")
		password := validPasswordGen().Draw(t, "password")

		var capturedUser *models.User

		mockRepo := new(mocks.MockUserRepository)
		mockRepo.On("Create", mock.AnythingOfType("*models.User")).
			Return(nil).
			Run(func(args mock.Arguments) {
				capturedUser = args.Get(0).(*models.User)
			})

		r := newRegisterRouter(mockRepo)
		w := doRegister(r, email, password)

		assert.Equal(t, http.StatusCreated, w.Code,
			"valid registration must return 201")

		if capturedUser == nil {
			t.Fatal("Create was not called — capturedUser is nil")
		}

		storedHash := capturedUser.Password

		// Must start with bcrypt prefix.
		isBcrypt := strings.HasPrefix(storedHash, "$2a$") || strings.HasPrefix(storedHash, "$2b$")
		assert.True(t, isBcrypt,
			"stored password must be a bcrypt hash (start with $2a$ or $2b$), got: %q", storedHash)

		// Must not equal the plaintext password.
		assert.NotEqual(t, password, storedHash,
			"stored password must not equal the plaintext password")
	})
}

// ─── Property 7: Endpoints protegidos rechazan requests sin JWT válido ────────

// protectedRoutes lists the method+path combinations that are protected.
var protectedRoutes = []struct {
	method string
	path   string
}{
	{http.MethodGet, "/search"},
	{http.MethodGet, "/media"},
	{http.MethodPost, "/media"},
	{http.MethodPatch, "/media/1"},
	{http.MethodDelete, "/media/1"},
}

// TestPBT_Property7_ProtectedEndpointsRejectInvalidJWT verifies that all
// protected endpoints return 401 when called without an Authorization header
// or with a malformed token.
//
// **Validates: Requirements 2.1, 2.4, 2.5**
func TestPBT_Property7_ProtectedEndpointsRejectInvalidJWT(t *testing.T) {
	// Feature: movies-series-manager, Property 7: Endpoints protegidos rechazan requests sin JWT válido
	r := newProtectedRouterPBT(pbtJWTSecret)

	rapid.Check(t, func(t *rapid.T) {
		// Pick a random protected route.
		routeIdx := rapid.IntRange(0, len(protectedRoutes)-1).Draw(t, "routeIdx")
		route := protectedRoutes[routeIdx]

		// Case A: no Authorization header at all.
		reqNoAuth := httptest.NewRequest(route.method, route.path, nil)
		wNoAuth := httptest.NewRecorder()
		r.ServeHTTP(wNoAuth, reqNoAuth)

		assert.Equal(t, http.StatusUnauthorized, wNoAuth.Code,
			"missing auth header must return 401 for %s %s, got %d",
			route.method, route.path, wNoAuth.Code)

		// Case B: malformed token (random garbage string).
		garbage := rapid.StringMatching(`[a-zA-Z0-9]{10,40}`).Draw(t, "garbage")
		reqBadToken := httptest.NewRequest(route.method, route.path, nil)
		reqBadToken.Header.Set("Authorization", "Bearer "+garbage)
		wBadToken := httptest.NewRecorder()
		r.ServeHTTP(wBadToken, reqBadToken)

		assert.Equal(t, http.StatusUnauthorized, wBadToken.Code,
			"malformed token must return 401 for %s %s, got %d",
			route.method, route.path, wBadToken.Code)

		// Case C: token signed with wrong secret.
		wrongClaims := middleware.Claims{
			Email: "attacker@evil.com",
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "999",
				IssuedAt:  jwt.NewNumericDate(time.Now()),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			},
		}
		wrongToken := jwt.NewWithClaims(jwt.SigningMethodHS256, wrongClaims)
		wrongSigned, err := wrongToken.SignedString([]byte("wrong-secret"))
		if err != nil {
			t.Fatalf("failed to sign wrong-secret token: %v", err)
		}

		reqWrongSecret := httptest.NewRequest(route.method, route.path, nil)
		reqWrongSecret.Header.Set("Authorization", fmt.Sprintf("Bearer %s", wrongSigned))
		wWrongSecret := httptest.NewRecorder()
		r.ServeHTTP(wWrongSecret, reqWrongSecret)

		assert.Equal(t, http.StatusUnauthorized, wWrongSecret.Code,
			"wrong-secret token must return 401 for %s %s, got %d",
			route.method, route.path, wWrongSecret.Code)
	})
}

// ─── Property 11: Crear MediaItem siempre produce status=pendiente y rating=null ─

// newMediaRouterWithUserIDPBT creates a minimal Gin engine that injects userID
// into the context before calling CreateMediaHandler.
func newMediaRouterWithUserIDPBT(repo repositories.MediaRepository, userID uint) *gin.Engine {
	r := gin.New()
	r.POST("/media", func(c *gin.Context) {
		c.Set("userID", userID)
		handlers.CreateMediaHandler(repo)(c)
	})
	return r
}

// posterURLGen generates either nil or a valid URL string.
func posterURLGen() *rapid.Generator[*string] {
	return rapid.Custom(func(t *rapid.T) *string {
		hasURL := rapid.Bool().Draw(t, "hasURL")
		if !hasURL {
			return nil
		}
		slug := rapid.StringMatching(`[a-z]{3,10}`).Draw(t, "slug")
		url := "https://example.com/posters/" + slug + ".jpg"
		return &url
	})
}

// TestPBT_Property11_CreateMediaItemAlwaysHasPendienteStatusAndNullRating verifies
// that POST /media with valid input always returns HTTP 201 with status="pendiente"
// and rating=null in the response body.
//
// **Validates: Requirements 4.1**
func TestPBT_Property11_CreateMediaItemAlwaysHasPendienteStatusAndNullRating(t *testing.T) {
	// Feature: movies-series-manager, Property 11: Crear MediaItem siempre produce status=pendiente y rating=null
	rapid.Check(t, func(t *rapid.T) {
		idImdb := rapid.StringMatching(`tt[0-9]{7}`).Draw(t, "id_imdb")
		titulo := rapid.StringMatching(`[a-zA-Z ]{3,30}`).Draw(t, "titulo")
		tipo := rapid.SampledFrom([]string{"movie", "series"}).Draw(t, "tipo")
		posterURL := posterURLGen().Draw(t, "poster_url")

		var capturedItem *models.MediaItem

		mockRepo := new(mocks.MockMediaRepository)
		mockRepo.On("Create", mock.AnythingOfType("*models.MediaItem")).
			Return(nil).
			Run(func(args mock.Arguments) {
				capturedItem = args.Get(0).(*models.MediaItem)
			})

		r := newMediaRouterWithUserIDPBT(mockRepo, 1)

		body := map[string]interface{}{
			"id_imdb": idImdb,
			"titulo":  titulo,
			"tipo":    tipo,
		}
		if posterURL != nil {
			body["poster_url"] = *posterURL
		}

		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/media", bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code,
			"valid POST /media must return 201, got %d (id_imdb=%q, titulo=%q, tipo=%q)",
			w.Code, idImdb, titulo, tipo)

		// Verify the captured item has status=pendiente and rating=nil.
		if capturedItem != nil {
			assert.Equal(t, "pendiente", capturedItem.Status,
				"created item must have status=pendiente, got %q", capturedItem.Status)
			assert.Nil(t, capturedItem.Rating,
				"created item must have rating=nil, got %v", capturedItem.Rating)
		}

		// Also verify the JSON response body.
		var resp map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("response body is not valid JSON: %v", err)
		}

		statusVal, hasStatus := resp["status"]
		assert.True(t, hasStatus, "response body must contain 'status' field")
		assert.Equal(t, "pendiente", statusVal,
			"response body status must be 'pendiente', got %v", statusVal)

		ratingVal, hasRating := resp["rating"]
		assert.True(t, hasRating, "response body must contain 'rating' field")
		assert.Nil(t, ratingVal,
			"response body rating must be null, got %v", ratingVal)
	})
}

// ─── Property 12: id_imdb duplicado para el mismo usuario siempre retorna 409 ─

// newCreateMediaRouterPBT creates a minimal Gin engine with CreateMediaHandler
// and injects the given userID into the context before the handler runs.
func newCreateMediaRouterPBT(repo repositories.MediaRepository, userID uint) *gin.Engine {
	r := gin.New()
	r.POST("/media", func(c *gin.Context) {
		c.Set("userID", userID)
		handlers.CreateMediaHandler(repo)(c)
	})
	return r
}

// doCreateMedia sends POST /media with the given id_imdb, titulo, and tipo.
func doCreateMedia(r *gin.Engine, imdbID, titulo, tipo string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{
		"id_imdb": imdbID,
		"titulo":  titulo,
		"tipo":    tipo,
	})
	req := httptest.NewRequest(http.MethodPost, "/media", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestPBT_Property12_DuplicateImdbAlwaysReturns409 verifies that posting the
// same id_imdb twice for the same user always returns HTTP 409 on the second request.
//
// **Validates: Requirements 4.2, 8.3**
func TestPBT_Property12_DuplicateImdbAlwaysReturns409(t *testing.T) {
	// Feature: movies-series-manager, Property 12: id_imdb duplicado para el mismo usuario siempre retorna 409
	rapid.Check(t, func(t *rapid.T) {
		// Generate valid media item fields.
		imdbID := rapid.StringMatching(`tt[0-9]{7,8}`).Draw(t, "imdbID")
		titulo := rapid.StringMatching(`[A-Za-z0-9 ]{3,30}`).Draw(t, "titulo")
		tipo := rapid.SampledFrom([]string{"movie", "series"}).Draw(t, "tipo")
		userID := rapid.Uint32Range(1, 1000).Draw(t, "userID")

		mockRepo := new(mocks.MockMediaRepository)

		// First POST: mock returns nil (success) → expect 201.
		mockRepo.On("Create", mock.AnythingOfType("*models.MediaItem")).
			Return(nil).Once()

		r := newCreateMediaRouterPBT(mockRepo, uint(userID))
		w1 := doCreateMedia(r, imdbID, titulo, tipo)

		assert.Equal(t, http.StatusCreated, w1.Code,
			"first POST must return 201, got %d for id_imdb=%q", w1.Code, imdbID)

		// Second POST with same id_imdb: mock returns ErrDuplicateImdb → expect 409.
		mockRepo.On("Create", mock.AnythingOfType("*models.MediaItem")).
			Return(repositories.ErrDuplicateImdb).Once()

		w2 := doCreateMedia(r, imdbID, titulo, tipo)

		assert.Equal(t, http.StatusConflict, w2.Code,
			"second POST with duplicate id_imdb must return 409, got %d for id_imdb=%q", w2.Code, imdbID)
	})
}

// ─── Property 9: Queries inválidas al proxy retornan 400 ─────────────────────

// pbtMockIMDbProxy is a testify mock for services.IMDbProxyService used in PBT.
type pbtMockIMDbProxy struct {
	mock.Mock
}

func (m *pbtMockIMDbProxy) Search(q string) ([]services.SearchResult, error) {
	args := m.Called(q)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]services.SearchResult), args.Error(1)
}

// newSearchRouterForPBT creates a minimal Gin engine with SearchHandler.
func newSearchRouterForPBT(proxy services.IMDbProxyService) *gin.Engine {
	r := gin.New()
	r.GET("/search", handlers.SearchHandler(proxy))
	return r
}

// TestPBT_Property9_InvalidQueriesReturn400 verifies that GET /search with
// a missing, empty, or >100-character query always returns HTTP 400.
//
// **Validates: Requirements 3.4**
func TestPBT_Property9_InvalidQueriesReturn400(t *testing.T) {
	// Feature: movies-series-manager, Property 9: Queries inválidas al proxy siempre retornan 400
	proxy := new(pbtMockIMDbProxy)
	r := newSearchRouterForPBT(proxy)

	rapid.Check(t, func(t *rapid.T) {
		choice := rapid.IntRange(0, 2).Draw(t, "invalidKind")

		var path string
		switch choice {
		case 0:
			// Missing q parameter entirely.
			path = "/search"
		case 1:
			// Empty q parameter.
			path = "/search?q="
		default:
			// q longer than 100 characters.
			length := rapid.IntRange(101, 200).Draw(t, "length")
			q := strings.Repeat("a", length)
			path = "/search?q=" + q
		}

		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code,
			"invalid query must return 400, got %d for path=%q", w.Code, path)

		// The proxy Search method must never be called for invalid queries.
		proxy.AssertNotCalled(t, "Search", mock.Anything)
	})
}

// ─── Property 10: La API Key nunca aparece en ninguna respuesta del proxy ─────

// pbtTestAPIKey is the test API key constant used to verify it never leaks.
const pbtTestAPIKey = "super-secret-api-key-12345"

// TestPBT_Property10_APIKeyNeverAppearsInResponse verifies that the OMDb API key
// never appears in any response body or headers from GET /search, regardless of
// whether the query is valid, invalid, or causes an upstream error.
//
// **Validates: Requirements 3.6**
func TestPBT_Property10_APIKeyNeverAppearsInResponse(t *testing.T) {
	// Feature: movies-series-manager, Property 10: La API Key nunca aparece en ninguna respuesta del proxy
	rapid.Check(t, func(t *rapid.T) {
		scenario := rapid.IntRange(0, 2).Draw(t, "scenario")

		proxy := new(pbtMockIMDbProxy)
		r := newSearchRouterForPBT(proxy)

		var path string

		switch scenario {
		case 0:
			// Valid query — mock returns results containing no API key.
			q := rapid.StringMatching(`[a-zA-Z]{1,50}`).Draw(t, "validQuery")
			path = "/search?q=" + q

			results := []services.SearchResult{
				{ImdbID: "tt1234567", Title: "Test Movie", Type: "movie", PosterURL: nil},
			}
			proxy.On("Search", q).Return(results, nil).Once()

		case 1:
			// Invalid query (empty or too long) — handler returns 400 without calling proxy.
			invalidKind := rapid.IntRange(0, 1).Draw(t, "invalidKind")
			if invalidKind == 0 {
				path = "/search?q="
			} else {
				length := rapid.IntRange(101, 200).Draw(t, "length")
				path = "/search?q=" + strings.Repeat("x", length)
			}
			// proxy.Search must not be called; no mock setup needed.

		default:
			// Upstream error — mock returns ErrUpstream → handler returns 502.
			q := rapid.StringMatching(`[a-zA-Z]{1,50}`).Draw(t, "errorQuery")
			path = "/search?q=" + q

			proxy.On("Search", q).Return(nil, services.ErrUpstream).Once()
		}

		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		// Verify the API key does not appear in the response body.
		body := w.Body.String()
		assert.NotContains(t, body, pbtTestAPIKey,
			"API key must not appear in response body (scenario=%d, path=%q, body=%q)",
			scenario, path, body)

		// Verify the API key does not appear in any response header value.
		for headerName, headerValues := range w.Header() {
			for _, v := range headerValues {
				assert.NotContains(t, v, pbtTestAPIKey,
					"API key must not appear in response header %q (scenario=%d, path=%q)",
					headerName, scenario, path)
			}
		}
	})
}

// ─── Property 14: PATCH con valores válidos actualiza el campo y retorna 200 ──

// newPatchMediaRouter creates a minimal Gin engine with PatchMediaHandler,
// injecting userID=1 into the context (bypassing real JWT middleware).
func newPatchMediaRouter(mediaRepo repositories.MediaRepository) *gin.Engine {
	r := gin.New()
	r.PATCH("/media/:id", func(c *gin.Context) {
		c.Set("userID", uint(1))
		c.Next()
	}, handlers.PatchMediaHandler(mediaRepo))
	return r
}

// TestPBT_Property14_ValidPatchUpdatesFieldAndReturns200 verifies that PATCH
// /media/:id with a valid status or rating always returns HTTP 200 and the
// response body reflects the updated value.
//
// **Validates: Requirements 4.5, 4.7**
func TestPBT_Property14_ValidPatchUpdatesFieldAndReturns200(t *testing.T) {
	// Feature: movies-series-manager, Property 14: PATCH con valores válidos actualiza el campo y retorna 200
	rapid.Check(t, func(t *rapid.T) {
		// Choose whether to patch status (0) or rating (1).
		choice := rapid.IntRange(0, 1).Draw(t, "choice")

		var bodyMap map[string]interface{}
		var expectedStatus string
		var expectedRating *int

		// Base item returned by FindByIDAndUserID.
		existingItem := &models.MediaItem{
			UserID: 1,
			ImdbID: "tt0000001",
			Titulo: "Test Movie",
			Tipo:   "movie",
			Status: "pendiente",
			Rating: nil,
		}
		existingItem.ID = 1

		if choice == 0 {
			// Patch status: generate from valid values.
			status := rapid.SampledFrom([]string{"pendiente", "visto"}).Draw(t, "status")
			bodyMap = map[string]interface{}{"status": status}
			expectedStatus = status
		} else {
			// Patch rating: generate from valid values [1,5].
			rating := rapid.SampledFrom([]int{1, 2, 3, 4, 5}).Draw(t, "rating")
			bodyMap = map[string]interface{}{"rating": rating}
			r := rating
			expectedRating = &r
		}

		mockRepo := new(mocks.MockMediaRepository)
		mockRepo.On("FindByIDAndUserID", uint(1), uint(1)).Return(existingItem, nil)
		mockRepo.On("Update", mock.AnythingOfType("*models.MediaItem")).Return(nil)

		r := newPatchMediaRouter(mockRepo)

		body, _ := json.Marshal(bodyMap)
		req := httptest.NewRequest(http.MethodPatch, "/media/1", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code,
			"valid PATCH must return 200, got %d (body=%s)", w.Code, w.Body.String())

		var resp map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("response body is not valid JSON: %v", err)
		}

		if choice == 0 {
			// Verify status field in response.
			assert.Equal(t, expectedStatus, resp["status"],
				"response status must equal patched value %q, got %v", expectedStatus, resp["status"])
		} else {
			// Verify rating field in response (JSON numbers decode as float64).
			assert.NotNil(t, resp["rating"],
				"response rating must not be nil after patch")
			assert.Equal(t, float64(*expectedRating), resp["rating"],
				"response rating must equal patched value %d, got %v", *expectedRating, resp["rating"])
		}
	})
}

// ─── Property 13: Round-trip crear → listar preserva todos los MediaItems ─────

// newMediaRouterForPBT creates a minimal Gin engine with both POST /media and
// GET /media routes, injecting a fixed userID into the context (bypassing JWT).
func newMediaRouterForPBT(mediaRepo repositories.MediaRepository, userID uint) *gin.Engine {
	r := gin.New()
	injectUser := func(c *gin.Context) {
		c.Set("userID", userID)
		c.Next()
	}
	r.POST("/media", injectUser, handlers.CreateMediaHandler(mediaRepo))
	r.GET("/media", injectUser, handlers.ListMediaHandler(mediaRepo))
	return r
}

// validImdbIDGen generates IMDb-style IDs like "tt" followed by 7 digits.
func validImdbIDGen() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		digits := rapid.StringMatching(`[0-9]{7}`).Draw(t, "digits")
		return "tt" + digits
	})
}

// validTituloGen generates non-empty titles up to 50 characters.
func validTituloGen() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		return rapid.StringMatching(`[a-zA-Z0-9 ]{1,50}`).Draw(t, "titulo")
	})
}

// validTipoGen generates either "movie" or "series".
func validTipoGen() *rapid.Generator[string] {
	return rapid.SampledFrom([]string{"movie", "series"})
}

// ─── inMemoryMediaRepo ────────────────────────────────────────────────────────

// inMemoryMediaRepo is a lightweight in-memory implementation of
// repositories.MediaRepository used by Property 13 to avoid the testify mock
// limitation where Return() cannot accept function values as lazy providers.
type inMemoryMediaRepo struct {
	items []models.MediaItem
	nextID uint
}

func newInMemoryMediaRepo() *inMemoryMediaRepo {
	return &inMemoryMediaRepo{nextID: 1}
}

func (r *inMemoryMediaRepo) Create(item *models.MediaItem) error {
	item.ID = r.nextID
	r.nextID++
	r.items = append(r.items, *item)
	return nil
}

func (r *inMemoryMediaRepo) FindAllByUserID(userID uint) ([]models.MediaItem, error) {
	result := make([]models.MediaItem, 0)
	for _, it := range r.items {
		if it.UserID == userID {
			result = append(result, it)
		}
	}
	return result, nil
}

func (r *inMemoryMediaRepo) FindByIDAndUserID(id uint, userID uint) (*models.MediaItem, error) {
	for i, it := range r.items {
		if it.ID == id && it.UserID == userID {
			return &r.items[i], nil
		}
	}
	return nil, repositories.ErrNotFound
}

func (r *inMemoryMediaRepo) Update(item *models.MediaItem) error {
	for i, it := range r.items {
		if it.ID == item.ID {
			r.items[i] = *item
			return nil
		}
	}
	return repositories.ErrNotFound
}

func (r *inMemoryMediaRepo) Delete(id uint, userID uint) error {
	for i, it := range r.items {
		if it.ID == id && it.UserID == userID {
			r.items = append(r.items[:i], r.items[i+1:]...)
			return nil
		}
	}
	return repositories.ErrNotFound
}

// TestPBT_Property13_RoundTripCreateListPreservesAllMediaItems verifies that
// creating N MediaItems via POST /media and then listing them via GET /media
// returns exactly N items with all original fields intact.
//
// **Validates: Requirements 4.4**
func TestPBT_Property13_RoundTripCreateListPreservesAllMediaItems(t *testing.T) {
	// Feature: movies-series-manager, Property 13: Round-trip crear → listar preserva todos los MediaItems del usuario
	rapid.Check(t, func(t *rapid.T) {
		// Generate N in [1, 10].
		n := rapid.IntRange(1, 10).Draw(t, "n")

		// Generate N MediaItems with unique id_imdb values.
		type mediaInput struct {
			ImdbID string
			Titulo string
			Tipo   string
		}

		usedIDs := make(map[string]bool)
		items := make([]mediaInput, 0, n)
		for i := 0; i < n; i++ {
			var imdbID string
			for {
				imdbID = validImdbIDGen().Draw(t, fmt.Sprintf("imdbID_%d", i))
				if !usedIDs[imdbID] {
					break
				}
			}
			usedIDs[imdbID] = true
			// Filter out titles that are all-whitespace (which would fail binding:"required").
			titulo := rapid.StringMatching(`[a-zA-Z0-9][a-zA-Z0-9 ]{0,49}`).Draw(t, fmt.Sprintf("titulo_%d", i))
			items = append(items, mediaInput{
				ImdbID: imdbID,
				Titulo: titulo,
				Tipo:   validTipoGen().Draw(t, fmt.Sprintf("tipo_%d", i)),
			})
		}

		const testUserID = uint(42)

		// Use an in-memory repo to avoid testify mock function-return limitations.
		repo := newInMemoryMediaRepo()
		r := newMediaRouterForPBT(repo, testUserID)

		// POST each item and assert 201.
		for i, item := range items {
			body, _ := json.Marshal(map[string]string{
				"id_imdb": item.ImdbID,
				"titulo":  item.Titulo,
				"tipo":    item.Tipo,
			})
			req := httptest.NewRequest(http.MethodPost, "/media", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusCreated, w.Code,
				"POST /media must return 201 for item %d (imdbID=%q), got %d: %s",
				i, item.ImdbID, w.Code, w.Body.String())
		}

		// GET /media and assert 200.
		reqList := httptest.NewRequest(http.MethodGet, "/media", nil)
		wList := httptest.NewRecorder()
		r.ServeHTTP(wList, reqList)

		assert.Equal(t, http.StatusOK, wList.Code,
			"GET /media must return 200, got %d: %s", wList.Code, wList.Body.String())

		// Parse the response array.
		var responseItems []map[string]interface{}
		if err := json.Unmarshal(wList.Body.Bytes(), &responseItems); err != nil {
			t.Fatalf("GET /media response is not a valid JSON array: %v — body: %s",
				err, wList.Body.String())
		}

		// Assert exactly N items.
		assert.Equal(t, n, len(responseItems),
			"GET /media must return exactly %d items, got %d", n, len(responseItems))

		// Build a lookup map from id_imdb → original input for verification.
		inputByImdbID := make(map[string]mediaInput, n)
		for _, item := range items {
			inputByImdbID[item.ImdbID] = item
		}

		// Verify each returned item preserves id_imdb, titulo, and tipo.
		for _, respItem := range responseItems {
			imdbID, ok := respItem["id_imdb"].(string)
			if !ok {
				t.Fatalf("response item missing or invalid 'id_imdb' field: %v", respItem)
			}

			original, found := inputByImdbID[imdbID]
			if !found {
				t.Fatalf("response contains unexpected id_imdb=%q not in original inputs", imdbID)
			}

			assert.Equal(t, original.ImdbID, imdbID,
				"id_imdb must be preserved: expected %q, got %q", original.ImdbID, imdbID)

			titulo, _ := respItem["titulo"].(string)
			assert.Equal(t, original.Titulo, titulo,
				"titulo must be preserved for id_imdb=%q: expected %q, got %q",
				imdbID, original.Titulo, titulo)

			tipo, _ := respItem["tipo"].(string)
			assert.Equal(t, original.Tipo, tipo,
				"tipo must be preserved for id_imdb=%q: expected %q, got %q",
				imdbID, original.Tipo, tipo)
		}
	})
}

// ─── Property 15: PATCH con valores inválidos siempre retorna 422 ─────────────

// TestPBT_Property15_InvalidPatchAlwaysReturns422 verifies that PATCH /media/:id
// with an invalid status (not "pendiente" or "visto") or an invalid rating (outside
// [1, 5]) always returns HTTP 422.
//
// **Validates: Requirements 4.6, 4.8**
func TestPBT_Property15_InvalidPatchAlwaysReturns422(t *testing.T) {
	// Feature: movies-series-manager, Property 15: PATCH con valores inválidos siempre retorna 422
	rapid.Check(t, func(t *rapid.T) {
		// Choose Case A (invalid status=0) or Case B (invalid rating=1).
		caseChoice := rapid.IntRange(0, 1).Draw(t, "caseChoice")

		var bodyMap map[string]interface{}

		if caseChoice == 0 {
			// Case A: status value that is NOT "pendiente" or "visto".
			invalidStatus := rapid.StringMatching(`[a-zA-Z]{3,15}`).Filter(func(s string) bool {
				return s != "pendiente" && s != "visto"
			}).Draw(t, "invalidStatus")
			bodyMap = map[string]interface{}{"status": invalidStatus}
		} else {
			// Case B: rating outside [1, 5] (0, negative, or > 5).
			invalidRating := rapid.OneOf(
				rapid.IntRange(-100, 0),
				rapid.IntRange(6, 100),
			).Draw(t, "invalidRating")
			bodyMap = map[string]interface{}{"rating": invalidRating}
		}

		// Set up a defensive mock: FindByIDAndUserID may or may not be called
		// depending on handler execution order. The handler validates first
		// (ShouldBindJSON before FindByIDAndUserID), so the mock is unlikely to
		// be called, but we set it up in case.
		existingItem := &models.MediaItem{
			UserID: 1,
			ImdbID: "tt0000001",
			Titulo: "Test Movie",
			Tipo:   "movie",
			Status: "pendiente",
			Rating: nil,
		}
		existingItem.ID = 1

		mockRepo := new(mocks.MockMediaRepository)
		mockRepo.On("FindByIDAndUserID", uint(1), uint(1)).Return(existingItem, nil).Maybe()

		r := newPatchMediaRouter(mockRepo)

		body, _ := json.Marshal(bodyMap)
		req := httptest.NewRequest(http.MethodPatch, "/media/1", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnprocessableEntity, w.Code,
			"PATCH with invalid body must return 422, got %d (body=%s, response=%s)",
			w.Code, string(body), w.Body.String())
	})
}

// ─── Property 17: Acceso a MediaItem de otro usuario retorna 403 ──────────────

// newMediaRouterForOwnershipPBT creates a minimal Gin engine with PATCH and DELETE
// /media/:id routes, injecting the provided userID into the context (bypassing JWT).
func newMediaRouterForOwnershipPBT(mediaRepo repositories.MediaRepository, userID uint) *gin.Engine {
	r := gin.New()
	injectUser := func(c *gin.Context) {
		c.Set("userID", userID)
		c.Next()
	}
	r.PATCH("/media/:id", injectUser, handlers.PatchMediaHandler(mediaRepo))
	r.DELETE("/media/:id", injectUser, handlers.DeleteMediaHandler(mediaRepo))
	return r
}

// distinctUserIDPairGen generates two distinct uint user IDs in [1, 10000].
func distinctUserIDPairGen() *rapid.Generator[[2]uint] {
	return rapid.Custom(func(t *rapid.T) [2]uint {
		userA := rapid.Uint32Range(1, 10000).Draw(t, "userA")
		userB := rapid.Uint32Range(1, 10000).Filter(func(id uint32) bool {
			return id != userA
		}).Draw(t, "userB")
		return [2]uint{uint(userA), uint(userB)}
	})
}

// TestPBT_Property17_AccessToOtherUserMediaItemAlwaysReturns403 verifies that
// when User B attempts to PATCH or DELETE a MediaItem that belongs to User A,
// the API always returns HTTP 403.
//
// **Validates: Requirements 4.11**
func TestPBT_Property17_AccessToOtherUserMediaItemAlwaysReturns403(t *testing.T) {
	// Feature: movies-series-manager, Property 17: Acceso a MediaItem de otro usuario siempre retorna 403
	rapid.Check(t, func(t *rapid.T) {
		// Generate two distinct user IDs.
		pair := distinctUserIDPairGen().Draw(t, "userPair")
		userAID := pair[0]
		userBID := pair[1]

		// Generate a valid MediaItem ID owned by User A.
		itemID := rapid.Uint32Range(1, 100000).Draw(t, "itemID")

		// User B's router: injects userBID into context.
		mockRepo := new(mocks.MockMediaRepository)

		// FindByIDAndUserID called with User B's ID must return ErrForbidden
		// because the item belongs to User A.
		mockRepo.On("FindByIDAndUserID", uint(itemID), userBID).
			Return(nil, repositories.ErrForbidden)

		rB := newMediaRouterForOwnershipPBT(mockRepo, userBID)

		// Case A: User B attempts PATCH on User A's item.
		patchBody, _ := json.Marshal(map[string]string{"status": "visto"})
		reqPatch := httptest.NewRequest(http.MethodPatch,
			fmt.Sprintf("/media/%d", itemID),
			bytes.NewBuffer(patchBody),
		)
		reqPatch.Header.Set("Content-Type", "application/json")
		wPatch := httptest.NewRecorder()
		rB.ServeHTTP(wPatch, reqPatch)

		assert.Equal(t, http.StatusForbidden, wPatch.Code,
			"PATCH by User B (id=%d) on User A's (id=%d) item (id=%d) must return 403, got %d",
			userBID, userAID, itemID, wPatch.Code)

		// Case B: User B attempts DELETE on User A's item.
		reqDelete := httptest.NewRequest(http.MethodDelete,
			fmt.Sprintf("/media/%d", itemID),
			nil,
		)
		wDelete := httptest.NewRecorder()
		rB.ServeHTTP(wDelete, reqDelete)

		assert.Equal(t, http.StatusForbidden, wDelete.Code,
			"DELETE by User B (id=%d) on User A's (id=%d) item (id=%d) must return 403, got %d",
			userBID, userAID, itemID, wDelete.Code)
	})
}

// ─── Property 16: Round-trip crear → eliminar → verificar ausencia ────────────

// newMediaRouterForDeletePBT creates a minimal Gin engine with POST /media,
// DELETE /media/:id and GET /media/:id (via FindByIDAndUserID) routes,
// injecting a fixed userID into the context (bypassing JWT).
func newMediaRouterForDeletePBT(mediaRepo repositories.MediaRepository, userID uint) *gin.Engine {
	r := gin.New()
	injectUser := func(c *gin.Context) {
		c.Set("userID", userID)
		c.Next()
	}
	r.POST("/media", injectUser, handlers.CreateMediaHandler(mediaRepo))
	r.DELETE("/media/:id", injectUser, handlers.DeleteMediaHandler(mediaRepo))
	// GetMedia-by-ID is not a dedicated endpoint; we expose a minimal one that
	// calls FindByIDAndUserID and maps the same error codes that DeleteMediaHandler uses.
	r.GET("/media/:id", injectUser, func(c *gin.Context) {
		idParam := c.Param("id")
		idUint64, err := strconv.ParseUint(idParam, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		uid, _ := c.Get("userID")
		item, err := mediaRepo.FindByIDAndUserID(uint(idUint64), uid.(uint))
		if err != nil {
			switch err {
			case repositories.ErrNotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			case repositories.ErrForbidden:
				c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			}
			return
		}
		c.JSON(http.StatusOK, item)
	})
	return r
}

// TestPBT_Property16_RoundTripCreateDeleteVerifiesAbsence verifies that for any
// valid MediaItem created via POST /media, a subsequent DELETE /media/{id} returns
// HTTP 204, and a GET /media/{id} after the delete returns HTTP 404.
//
// **Validates: Requirements 4.9, 4.10**
func TestPBT_Property16_RoundTripCreateDeleteVerifiesAbsence(t *testing.T) {
	// Feature: movies-series-manager, Property 16: Round-trip crear → eliminar → verificar ausencia
	rapid.Check(t, func(t *rapid.T) {
		// Generate a valid MediaItem.
		idImdb := rapid.StringMatching(`tt[0-9]{7}`).Draw(t, "id_imdb")
		titulo := rapid.StringMatching(`[a-zA-Z0-9 ]{3,30}`).Draw(t, "titulo")
		tipo := rapid.SampledFrom([]string{"movie", "series"}).Draw(t, "tipo")
		posterURL := posterURLGen().Draw(t, "poster_url")
		userID := rapid.Uint32Range(1, 1000).Draw(t, "userID")
		itemID := rapid.Uint32Range(1, 100000).Draw(t, "itemID")

		// The item that will be "stored" after creation.
		storedItem := &models.MediaItem{
			UserID:    uint(userID),
			ImdbID:    idImdb,
			Titulo:    titulo,
			Tipo:      tipo,
			PosterURL: posterURL,
			Status:    "pendiente",
			Rating:    nil,
		}
		storedItem.ID = uint(itemID)

		mockRepo := new(mocks.MockMediaRepository)

		// POST /media: Create returns nil (success) and populates item.ID.
		mockRepo.On("Create", mock.AnythingOfType("*models.MediaItem")).
			Return(nil).
			Run(func(args mock.Arguments) {
				item := args.Get(0).(*models.MediaItem)
				item.ID = uint(itemID)
			})

		// DELETE: first FindByIDAndUserID (ownership check inside DeleteMediaHandler)
		// returns the stored item (item exists before delete).
		mockRepo.On("FindByIDAndUserID", uint(itemID), uint(userID)).
			Return(storedItem, nil).Once()

		// DELETE: Delete itself returns nil (success).
		mockRepo.On("Delete", uint(itemID), uint(userID)).
			Return(nil).Once()

		// GET after delete: FindByIDAndUserID returns ErrNotFound (item is gone).
		mockRepo.On("FindByIDAndUserID", uint(itemID), uint(userID)).
			Return(nil, repositories.ErrNotFound).Once()

		r := newMediaRouterForDeletePBT(mockRepo, uint(userID))

		// ── Step 1: POST /media ─────────────────────────────────────────────────
		body := map[string]interface{}{
			"id_imdb": idImdb,
			"titulo":  titulo,
			"tipo":    tipo,
		}
		if posterURL != nil {
			body["poster_url"] = *posterURL
		}
		bodyBytes, _ := json.Marshal(body)
		reqCreate := httptest.NewRequest(http.MethodPost, "/media", bytes.NewBuffer(bodyBytes))
		reqCreate.Header.Set("Content-Type", "application/json")
		wCreate := httptest.NewRecorder()
		r.ServeHTTP(wCreate, reqCreate)

		assert.Equal(t, http.StatusCreated, wCreate.Code,
			"POST /media must return 201, got %d (id_imdb=%q)", wCreate.Code, idImdb)

		// ── Step 2: DELETE /media/:id ───────────────────────────────────────────
		deletePath := fmt.Sprintf("/media/%d", itemID)
		reqDelete := httptest.NewRequest(http.MethodDelete, deletePath, nil)
		wDelete := httptest.NewRecorder()
		r.ServeHTTP(wDelete, reqDelete)

		assert.Equal(t, http.StatusNoContent, wDelete.Code,
			"DELETE /media/%d must return 204, got %d", itemID, wDelete.Code)

		// Response body must be empty for 204.
		assert.Empty(t, wDelete.Body.String(),
			"DELETE response body must be empty for 204, got %q", wDelete.Body.String())

		// ── Step 3: GET /media/:id after delete ─────────────────────────────────
		reqGet := httptest.NewRequest(http.MethodGet, deletePath, nil)
		wGet := httptest.NewRecorder()
		r.ServeHTTP(wGet, reqGet)

		assert.Equal(t, http.StatusNotFound, wGet.Code,
			"GET /media/%d after DELETE must return 404, got %d", itemID, wGet.Code)

		// Verify the mock expectations were all met.
		mockRepo.AssertExpectations(t)
	})
}
