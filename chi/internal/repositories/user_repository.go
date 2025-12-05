package repositories

import (
	"chi-app/internal/models"
	"chi-app/internal/schemas"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(userIn schemas.UserCreate) (*models.User, error) {
	user := &models.User{
		Email:    userIn.Email,
		FullName: userIn.FullName,
	}
	if err := r.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) List(limit int) ([]models.User, error) {
	var users []models.User
	if err := r.db.Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
