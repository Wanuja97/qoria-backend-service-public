package repositories

import (
	"backend-service/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *models.PlatformUser) error
	FindByEmail(email string) (*models.PlatformUser, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(user *models.PlatformUser) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByEmail(email string) (*models.PlatformUser, error) {
	var user models.PlatformUser
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
