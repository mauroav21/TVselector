package repositories

import (
	"strings"

	"github.com/maurovilarino/tvselector/backend/models"
	"gorm.io/gorm"
)

// UserRepository defines the persistence operations for User entities.
type UserRepository interface {
	Create(user *models.User) error
	FindByEmail(email string) (*models.User, error)
}

// userRepository is the GORM-backed implementation of UserRepository.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository backed by the given *gorm.DB.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create inserts a new User record into the database.
// Returns ErrDuplicateEmail if the email violates the unique constraint.
func (r *userRepository) Create(user *models.User) error {
	if err := r.db.Create(user).Error; err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint") {
			return ErrDuplicateEmail
		}
		return err
	}
	return nil
}

// FindByEmail retrieves a User by email address.
// Returns ErrNotFound if no matching record exists.
func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}
