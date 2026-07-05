//go:build integration

// Package integration contains integration tests that spin up a real PostgreSQL
// container using testcontainers-go, run AutoMigrate, and verify database-level
// constraints are correctly mapped to HTTP responses by the Gin handlers.
//
// Validates: Requirements 8.2, 8.3, 8.4
package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/maurovilarino/tvselector/backend/handlers"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/repositories"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// db is the shared GORM connection to the test PostgreSQL container.
// It is initialised in TestMain and used by all tests in this package.
var db *gorm.DB

// TestMain starts a PostgreSQL container, runs AutoMigrate, executes all tests,
// and terminates the container on exit.
func TestMain(m *testing.M) {
	ctx := context.Background()

	// ── 1. Launch the PostgreSQL container ──────────────────────────────────
	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpassword",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").
			WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start postgres container: %v\n", err)
		os.Exit(1)
	}

	defer func() {
		if termErr := container.Terminate(ctx); termErr != nil {
			fmt.Fprintf(os.Stderr, "failed to terminate postgres container: %v\n", termErr)
		}
	}()

	// ── 2. Build the DSN from the dynamic host and port ────────────────────
	host, err := container.Host(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get container host: %v\n", err)
		os.Exit(1)
	}

	mappedPort, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get mapped port: %v\n", err)
		os.Exit(1)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=testuser password=testpassword dbname=testdb sslmode=disable TimeZone=UTC",
		host,
		mappedPort.Port(),
	)

	// ── 3. Open GORM connection ────────────────────────────────────────────
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Suppress GORM logs during tests to keep output clean.
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open gorm connection: %v\n", err)
		os.Exit(1)
	}

	// ── 4. Run AutoMigrate ─────────────────────────────────────────────────
	if err := db.AutoMigrate(&models.User{}, &models.MediaItem{}); err != nil {
		fmt.Fprintf(os.Stderr, "automigrate failed: %v\n", err)
		os.Exit(1)
	}

	// ── 5. Run tests and exit with the result code ─────────────────────────
	os.Exit(m.Run())
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

// newTestRouter builds a minimal Gin engine that wires the CreateMedia handler
// with the given repository. It injects a pre-authenticated userID into the
// context so that the JWT middleware is bypassed for integration testing.
func newTestRouter(mediaRepo repositories.MediaRepository, userID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/media", func(c *gin.Context) {
		c.Set("userID", userID)
		handlers.CreateMediaHandler(mediaRepo)(c)
	})
	return r
}

// makeCreateMediaBody returns the JSON bytes for a CreateMediaRequest.
func makeCreateMediaBody(imdbID, titulo, tipo string) []byte {
	body, _ := json.Marshal(map[string]interface{}{
		"id_imdb": imdbID,
		"titulo":  titulo,
		"tipo":    tipo,
	})
	return body
}

// makeJWT mints a signed JWT carrying the given userID (used when we want to
// exercise the real JWT middleware path).
func makeJWT(userID uint, secret string) string {
	claims := jwt.MapClaims{
		"sub":   fmt.Sprintf("%d", userID),
		"email": "test@example.com",
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(secret))
	return signed
}

// createTestUser inserts a User directly in the DB and returns it.
func createTestUser(t *testing.T, email string) *models.User {
	t.Helper()
	user := &models.User{
		Email:    email,
		Password: "$2a$12$placeholder_bcrypt_hash_for_test_user",
	}
	require.NoError(t, db.Create(user).Error)
	return user
}

// cleanupTables deletes all rows from media_items and users between tests so
// each test runs in a clean state.
func cleanupTables(t *testing.T) {
	t.Helper()
	// Use Unscoped to remove soft-deleted rows as well.
	require.NoError(t, db.Unscoped().Where("1 = 1").Delete(&models.MediaItem{}).Error)
	require.NoError(t, db.Unscoped().Where("1 = 1").Delete(&models.User{}).Error)
}

// ─── Tests ───────────────────────────────────────────────────────────────────

// TestAutoMigrate_TablesExist verifies that AutoMigrate (executed in TestMain)
// created both the `users` and `media_items` tables in the PostgreSQL database.
//
// Validates: Requirements 8.2
func TestAutoMigrate_TablesExist(t *testing.T) {
	// Use the underlying *sql.DB to query information_schema directly.
	sqlDB, err := db.DB()
	require.NoError(t, err, "should be able to retrieve the underlying *sql.DB")

	tables := []string{"users", "media_items"}
	for _, table := range tables {
		t.Run(table, func(t *testing.T) {
			var exists int
			query := `
				SELECT 1
				FROM information_schema.tables
				WHERE table_schema = 'public'
				  AND table_name = $1
				LIMIT 1
			`
			row := sqlDB.QueryRow(query, table)
			err := row.Scan(&exists)
			// sql.ErrNoRows means the table was not found.
			require.NotErrorIs(t, err, sql.ErrNoRows,
				"table %q should exist after AutoMigrate", table)
			require.NoError(t, err, "unexpected error querying information_schema for table %q", table)
			assert.Equal(t, 1, exists, "table %q should exist", table)
		})
	}
}

// TestAutoMigrate_ColumnsExist verifies that AutoMigrate created the expected
// columns in both the `users` and `media_items` tables.
//
// Validates: Requirements 8.2
func TestAutoMigrate_ColumnsExist(t *testing.T) {
	sqlDB, err := db.DB()
	require.NoError(t, err)

	tableColumns := map[string][]string{
		"users": {
			"id", "created_at", "updated_at", "deleted_at",
			"email", "password",
		},
		"media_items": {
			"id", "created_at", "updated_at", "deleted_at",
			"user_id", "imdb_id", "titulo", "tipo",
			"poster_url", "status", "rating",
		},
	}

	for table, columns := range tableColumns {
		for _, col := range columns {
			t.Run(table+"/"+col, func(t *testing.T) {
				var exists int
				query := `
					SELECT 1
					FROM information_schema.columns
					WHERE table_schema = 'public'
					  AND table_name   = $1
					  AND column_name  = $2
					LIMIT 1
				`
				row := sqlDB.QueryRow(query, table, col)
				err := row.Scan(&exists)
				require.NotErrorIs(t, err, sql.ErrNoRows,
					"column %q in table %q should exist after AutoMigrate", col, table)
				require.NoError(t, err,
					"unexpected error querying information_schema for column %q in table %q", col, table)
				assert.Equal(t, 1, exists, "column %q should exist in table %q", col, table)
			})
		}
	}
}

// TestUniqueConstraint_UserImdb_Returns409 verifies that the unique constraint
// on (user_id, id_imdb) is enforced at the database level and that the handler
// maps the constraint violation to HTTP 409.
//
// Validates: Requirements 8.3, 4.2, Property 12
func TestUniqueConstraint_UserImdb_Returns409(t *testing.T) {
	t.Cleanup(func() { cleanupTables(t) })

	// Create a user to own the media items.
	user := createTestUser(t, "dup-test@example.com")

	mediaRepo := repositories.NewMediaRepository(db)
	router := newTestRouter(mediaRepo, user.ID)

	const imdbID = "tt1234567"

	// ── First POST: must succeed with 201 ────────────────────────────────────
	body := makeCreateMediaBody(imdbID, "Test Movie", "movie")
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/media", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code,
		"first insertion should return 201; body: %s", w.Body.String())

	// ── Second POST: same id_imdb for same user → must return 409 ────────────
	body = makeCreateMediaBody(imdbID, "Test Movie Duplicate", "series")
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/media", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code,
		"duplicate (user_id, id_imdb) should return 409; body: %s", w.Body.String())

	var respBody map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&respBody))
	assert.Equal(t, "item already in list", respBody["error"],
		"response body should contain the expected error message")
}

// TestUniqueConstraint_DifferentUsers_AllowSameImdb verifies that the unique
// constraint is scoped per user: two different users CAN have the same id_imdb.
//
// Validates: Requirements 8.3
func TestUniqueConstraint_DifferentUsers_AllowSameImdb(t *testing.T) {
	t.Cleanup(func() { cleanupTables(t) })

	userA := createTestUser(t, "user-a@example.com")
	userB := createTestUser(t, "user-b@example.com")

	const imdbID = "tt9999999"

	mediaRepo := repositories.NewMediaRepository(db)

	// User A adds the item — should succeed.
	routerA := newTestRouter(mediaRepo, userA.ID)
	body := makeCreateMediaBody(imdbID, "Shared Movie", "movie")
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/media", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	routerA.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code,
		"user A should be able to add the item; body: %s", w.Body.String())

	// User B adds the same item — should also succeed (different user).
	routerB := newTestRouter(mediaRepo, userB.ID)
	body = makeCreateMediaBody(imdbID, "Shared Movie", "movie")
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/media", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	routerB.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code,
		"user B should also be able to add the same id_imdb; body: %s", w.Body.String())
}

// TestDBConnectionError_Returns500 verifies that when the repository is backed
// by a closed/invalid DB connection, the handler returns HTTP 500.
//
// Validates: Requirements 8.4, Property 12 (error path)
func TestDBConnectionError_Returns500(t *testing.T) {
	// Open a separate GORM connection and then close the underlying *sql.DB so
	// all subsequent queries will fail with a connection error.
	brokenDB, err := gorm.Open(postgres.Open(
		// Use a DSN that will fail immediately — invalid port guarantees failure.
		"host=127.0.0.1 port=1 user=nobody password=nobody dbname=nobody sslmode=disable connect_timeout=1",
	), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	// The Open call itself may succeed (GORM is lazy), so we only care that
	// the subsequent query fails.  If it fails at Open time that is also fine.
	if err != nil {
		// GORM returned an error at dial time — the broken DB scenario is
		// confirmed; build a stub repo that always errors.
		t.Logf("gorm.Open returned error (expected for bad DSN): %v", err)
	}

	var mediaRepo repositories.MediaRepository
	if brokenDB != nil {
		// Close the underlying connection to force all future queries to fail.
		sqlDB, sqlErr := brokenDB.DB()
		if sqlErr == nil {
			_ = sqlDB.Close()
		}
		mediaRepo = repositories.NewMediaRepository(brokenDB)
	} else {
		// Fallback: use a always-failing mock repo.
		mediaRepo = &alwaysErrorRepo{}
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/media", func(c *gin.Context) {
		c.Set("userID", uint(1))
		handlers.CreateMediaHandler(mediaRepo)(c)
	})

	body := makeCreateMediaBody("tt0000001", "Error Movie", "movie")
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/media", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code,
		"a DB connection error should produce HTTP 500; body: %s", w.Body.String())

	var respBody map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&respBody))
	assert.Equal(t, "internal server error", respBody["error"])
}

// ─── alwaysErrorRepo ─────────────────────────────────────────────────────────

// alwaysErrorRepo is a MediaRepository stub whose Create method always returns
// a generic (non-duplicate) error, simulating a broken database connection.
type alwaysErrorRepo struct{}

func (r *alwaysErrorRepo) Create(_ *models.MediaItem) error {
	return fmt.Errorf("connection refused")
}

func (r *alwaysErrorRepo) FindAllByUserID(_ uint) ([]models.MediaItem, error) {
	return nil, fmt.Errorf("connection refused")
}

func (r *alwaysErrorRepo) FindByIDAndUserID(_ uint, _ uint) (*models.MediaItem, error) {
	return nil, fmt.Errorf("connection refused")
}

func (r *alwaysErrorRepo) Update(_ *models.MediaItem) error {
	return fmt.Errorf("connection refused")
}

func (r *alwaysErrorRepo) Delete(_ uint, _ uint) error {
	return fmt.Errorf("connection refused")
}
