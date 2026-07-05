package repositories

import (
	"strings"

	"github.com/maurovilarino/tvselector/backend/models"
	"gorm.io/gorm"
)

// MediaRepository defines the persistence operations for MediaItem entities.
type MediaRepository interface {
	Create(item *models.MediaItem) error
	FindAllByUserID(userID uint) ([]models.MediaItem, error)
	FindByIDAndUserID(id uint, userID uint) (*models.MediaItem, error)
	Update(item *models.MediaItem) error
	Delete(id uint, userID uint) error
}

type mediaRepository struct {
	db *gorm.DB
}

// NewMediaRepository creates a new MediaRepository backed by the given *gorm.DB.
func NewMediaRepository(db *gorm.DB) MediaRepository {
	return &mediaRepository{db: db}
}

// Create inserts a new MediaItem. Returns ErrDuplicateImdb when the unique
// constraint (user_id, id_imdb) is violated.
func (r *mediaRepository) Create(item *models.MediaItem) error {
	if err := r.db.Create(item).Error; err != nil {
		if isDuplicateKeyError(err) {
			return ErrDuplicateImdb
		}
		return err
	}
	return nil
}

// FindAllByUserID returns all non-deleted MediaItems belonging to userID.
func (r *mediaRepository) FindAllByUserID(userID uint) ([]models.MediaItem, error) {
	var items []models.MediaItem
	if err := r.db.Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// FindByIDAndUserID looks up a MediaItem by its primary key.
// Returns ErrNotFound when no record with that ID exists, and ErrForbidden
// when the record exists but belongs to a different user.
func (r *mediaRepository) FindByIDAndUserID(id uint, userID uint) (*models.MediaItem, error) {
	var item models.MediaItem
	if err := r.db.First(&item, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if item.UserID != userID {
		return nil, ErrForbidden
	}
	return &item, nil
}

// Update persists changes to an existing MediaItem.
func (r *mediaRepository) Update(item *models.MediaItem) error {
	return r.db.Save(item).Error
}

// Delete soft-deletes the MediaItem identified by id that belongs to userID.
func (r *mediaRepository) Delete(id uint, userID uint) error {
	return r.db.Delete(&models.MediaItem{}, "id = ? AND user_id = ?", id, userID).Error
}

// isDuplicateKeyError reports whether err originates from a unique-constraint
// violation in PostgreSQL (or SQLite, used in tests).
func isDuplicateKeyError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}
