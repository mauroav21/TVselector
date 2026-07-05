package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/maurovilarino/tvselector/backend/services"
)

// SearchHandler returns a Gin handler that proxies title searches to the IMDb/OMDb API.
// GET /search?q=<query>
//
// Responses:
//   - 200: array of SearchResult (may be empty)
//   - 400: missing, empty, or query exceeding 100 characters
//   - 502: upstream OMDb API error or unreachable
//   - 500: unexpected server error
func SearchHandler(imdbProxy services.IMDbProxyService) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Query("q")

		if q == "" || len(q) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "q must be between 1 and 100 characters"})
			return
		}

		results, err := imdbProxy.Search(q)
		if err != nil {
			if errors.Is(err, services.ErrUpstream) {
				c.JSON(http.StatusBadGateway, gin.H{"error": "upstream service unavailable"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, results)
	}
}
