package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/repositories"
)

// CreateMediaRequest holds the JSON body for POST /media.
type CreateMediaRequest struct {
	ImdbID    string  `json:"id_imdb"    binding:"required"`
	Titulo    string  `json:"titulo"     binding:"required"`
	Tipo      string  `json:"tipo"       binding:"required,oneof=movie series"`
	PosterURL *string `json:"poster_url"`
}

// CreateMediaHandler returns a Gin handler that adds a new MediaItem to the
// authenticated user's list.
// POST /media
//
// Responses:
//   - 201: item created successfully, returns the full MediaItem
//   - 409: id_imdb already exists in this user's list
//   - 422: request body failed validation
//   - 500: unexpected server error
func CreateMediaHandler(mediaRepo repositories.MediaRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateMediaRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}

		userID, _ := c.Get("userID")

		item := &models.MediaItem{
			UserID:    userID.(uint),
			ImdbID:    req.ImdbID,
			Titulo:    req.Titulo,
			Tipo:      req.Tipo,
			PosterURL: req.PosterURL,
			Status:    "pendiente",
			Rating:    nil,
		}

		if err := mediaRepo.Create(item); err != nil {
			if err == repositories.ErrDuplicateImdb {
				c.JSON(http.StatusConflict, gin.H{"error": "item already in list"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusCreated, item)
	}
}

// ListMediaHandler returns a Gin handler that retrieves all MediaItems
// belonging to the authenticated user.
// GET /media
//
// Responses:
//   - 200: returns a JSON array of MediaItems (empty array if none exist, never null)
//   - 500: unexpected server error
func ListMediaHandler(mediaRepo repositories.MediaRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")

		items, err := mediaRepo.FindAllByUserID(userID.(uint))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		// Ensure the response is always a JSON array, never null.
		if items == nil {
			items = []models.MediaItem{}
		}

		c.JSON(http.StatusOK, items)
	}
}

// PatchMediaRequest holds the JSON body for PATCH /media/:id.
// Both fields are optional; at least one should be provided.
type PatchMediaRequest struct {
	Status *string `json:"status" binding:"omitempty,oneof=pendiente visto"`
	Rating *int    `json:"rating" binding:"omitempty,min=1,max=5"`
}

// PatchMediaHandler returns a Gin handler that updates the status and/or rating
// of a MediaItem belonging to the authenticated user.
// PATCH /media/:id
//
// Responses:
//   - 200: item updated successfully, returns the full updated MediaItem
//   - 400: :id is not a valid numeric ID
//   - 403: item exists but belongs to a different user
//   - 404: item not found
//   - 422: request body failed validation (invalid status or rating out of range)
//   - 500: unexpected server error
func PatchMediaHandler(mediaRepo repositories.MediaRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse :id from the route.
		idParam := c.Param("id")
		idUint64, err := strconv.ParseUint(idParam, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		id := uint(idUint64)

		// Bind and validate the request body.
		var req PatchMediaRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}

		userID, _ := c.Get("userID")

		// Fetch the item, verifying existence and ownership.
		item, err := mediaRepo.FindByIDAndUserID(id, userID.(uint))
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

		// Apply the requested changes.
		if req.Status != nil {
			item.Status = *req.Status
		}
		if req.Rating != nil {
			item.Rating = req.Rating
		}

		if err := mediaRepo.Update(item); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

// DeleteMediaHandler returns a Gin handler that removes a MediaItem belonging
// to the authenticated user.
// DELETE /media/:id
//
// Responses:
//   - 204: item deleted successfully, no body
//   - 400: :id is not a valid numeric ID
//   - 403: item exists but belongs to a different user
//   - 404: item not found
//   - 500: unexpected server error
func DeleteMediaHandler(mediaRepo repositories.MediaRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse :id from the route.
		idParam := c.Param("id")
		idUint64, err := strconv.ParseUint(idParam, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		id := uint(idUint64)

		userID, _ := c.Get("userID")

		// Verify existence and ownership before deleting.
		if _, err := mediaRepo.FindByIDAndUserID(id, userID.(uint)); err != nil {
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

		if err := mediaRepo.Delete(id, userID.(uint)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.Status(http.StatusNoContent)
	}
}
