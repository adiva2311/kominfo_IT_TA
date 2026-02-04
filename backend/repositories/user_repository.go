package repositories

import (
	"kominfo_it/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user *models.User) error
	UpdateUser(id int, user *models.User) error
	CheckEmailValid(email string) (*models.User, error)
	GetAllUsers() ([]models.User, error)
	DeleteUser(id int) error
}

type UserRepositoryImpl struct {
	DB *gorm.DB
}

// CheckEmailValid implements [UserRepository].
func (u *UserRepositoryImpl) CheckEmailValid(email string) (*models.User, error) {
	var user models.User
	result := u.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// GetAllUsers implements [UserRepository].
func (u *UserRepositoryImpl) GetAllUsers() ([]models.User, error) {
	var users []models.User
	result := u.DB.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}
	return users, result.Error
}

// CreateUser implements [UserRepository].
func (u *UserRepositoryImpl) CreateUser(user *models.User) error {
	return u.DB.Create(user).Error
}

// DeleteUser implements [UserRepository].
func (u *UserRepositoryImpl) DeleteUser(id int) error {
	result := u.DB.Delete(&models.User{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// UpdateUser implements [UserRepository].
func (u *UserRepositoryImpl) UpdateUser(id int, user *models.User) error {
	result := u.DB.Model(&models.User{}).Where("id = ?", id).Updates(user)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{
		DB: db,
	}
}
