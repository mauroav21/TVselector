package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/repositories"
	"golang.org/x/crypto/bcrypt"
)

// RegisterRequest holds the JSON body for POST /register.
type RegisterRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

// RegisterResponse is the JSON body returned on successful registration.
type RegisterResponse struct {
	Email string `json:"email"`
}

// RegisterHandler returns a Gin handler that creates a new user account.
// bcryptCost controls the bcrypt work factor; pass bcrypt.DefaultCost (0) for
// production or bcrypt.MinCost (4) in tests to keep suites fast.
// POST /register
//
// Responses:
//   - 201: user created successfully
//   - 409: email already registered
//   - 422: request body failed validation
//   - 500: unexpected server error
func RegisterHandler(userRepo repositories.UserRepository, bcryptCost ...int) gin.HandlerFunc {
	cost := bcrypt.DefaultCost
	if len(bcryptCost) > 0 && bcryptCost[0] >= bcrypt.MinCost {
		cost = bcryptCost[0]
	}
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), cost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		user := &models.User{
			Email:    req.Email,
			Password: string(hash),
		}

		if err := userRepo.Create(user); err != nil {
			if err == repositories.ErrDuplicateEmail {
				c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusCreated, RegisterResponse{Email: user.Email})
	}
}

// LoginRequest holds the JSON body for POST /login.
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Claims defines the JWT payload structure.
type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// LoginHandler returns a Gin handler that authenticates a user and issues a JWT.
// POST /login
//
// Responses:
//   - 200: login successful, returns {"token": "<jwt>"}
//   - 401: invalid credentials (email not found or wrong password)
//   - 422: request body failed validation
func LoginHandler(userRepo repositories.UserRepository, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}

		user, err := userRepo.FindByEmail(req.Email)
		if err != nil {
			if err == repositories.ErrNotFound {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		now := time.Now()
		claims := Claims{
			Email: user.Email,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   fmt.Sprintf("%d", user.ID),
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(86400 * time.Second)),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(jwtSecret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": signed})
	}
}
