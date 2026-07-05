package mocks

import (
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a testify/mock implementation of repositories.UserRepository.
type MockUserRepository struct {
	mock.Mock
}

// Create mocks the Create method of UserRepository.
func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

// FindByEmail mocks the FindByEmail method of UserRepository.
func (m *MockUserRepository) FindByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}
