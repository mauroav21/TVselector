package mocks

import (
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/stretchr/testify/mock"
)

// MockMediaRepository is a testify mock implementation of repositories.MediaRepository.
type MockMediaRepository struct {
	mock.Mock
}

// Create mocks the Create method.
func (m *MockMediaRepository) Create(item *models.MediaItem) error {
	args := m.Called(item)
	return args.Error(0)
}

// FindAllByUserID mocks the FindAllByUserID method.
func (m *MockMediaRepository) FindAllByUserID(userID uint) ([]models.MediaItem, error) {
	args := m.Called(userID)
	result := args.Get(0)
	if result == nil {
		return nil, args.Error(1)
	}
	return result.([]models.MediaItem), args.Error(1)
}

// FindByIDAndUserID mocks the FindByIDAndUserID method.
func (m *MockMediaRepository) FindByIDAndUserID(id uint, userID uint) (*models.MediaItem, error) {
	args := m.Called(id, userID)
	result := args.Get(0)
	if result == nil {
		return nil, args.Error(1)
	}
	return result.(*models.MediaItem), args.Error(1)
}

// Update mocks the Update method.
func (m *MockMediaRepository) Update(item *models.MediaItem) error {
	args := m.Called(item)
	return args.Error(0)
}

// Delete mocks the Delete method.
func (m *MockMediaRepository) Delete(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}
