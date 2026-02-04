package services

import (
	"errors"
	"kominfo_it/dto"
	"kominfo_it/models"
	"kominfo_it/repositories"
	"kominfo_it/utils"
	"strings"
)

type UserService interface {
	CreateUser(userReq *models.User) (*dto.UserResponse, error)
	Login(loginReq *dto.LoginRequest) (*dto.LoginResponse, error)
	UpdateUser(id int, userReq *models.User) (*dto.UserResponse, error)
	GetAllUsers() ([]dto.UserResponse, error)
	DeleteUser(id int) error
}

type UserServiceImpl struct {
	UserRepo repositories.UserRepository
}

// Login implements [UserService].
func (u *UserServiceImpl) Login(loginReq *dto.LoginRequest) (*dto.LoginResponse, error) {
	// Normalize email
	email := strings.TrimSpace(strings.ToLower(loginReq.Email))

	// Check if email exists
	user, err := u.UserRepo.CheckEmailValid(email)
	if err != nil {
		return &dto.LoginResponse{}, errors.New("invalid email")
	}

	// Verify password
	if !utils.CheckPasswordHash(loginReq.Password, user.Password) {
		return &dto.LoginResponse{}, errors.New("invalid password")
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(int64(user.ID), user.Email)
	if err != nil {
		return &dto.LoginResponse{}, err
	}

	return dto.ToLoginResponse(token), nil
}

// CreateUser implements [UserService].
func (u *UserServiceImpl) CreateUser(userReq *models.User) (*dto.UserResponse, error) {
	// Hash the password
	hashedPassword, err := utils.HashPassword(userReq.Password)
	if err != nil {
		return &dto.UserResponse{}, errors.New("failed to hash password")
	}

	// Normalize email
	userReq.Email = strings.TrimSpace(strings.ToLower(userReq.Email))

	user := &models.User{
		Username: userReq.Username,
		Email:    userReq.Email,
		Password: hashedPassword,
	}

	err = u.UserRepo.CreateUser(user)
	if err != nil {
		return nil, err
	}

	return dto.ToUserResponse(user), nil
}

// DeleteUser implements [UserService].
func (u *UserServiceImpl) DeleteUser(id int) error {
	err := u.UserRepo.DeleteUser(id)
	if err != nil {
		return err
	}

	return nil
}

// GetAllUsers implements [UserService].
func (u *UserServiceImpl) GetAllUsers() ([]dto.UserResponse, error) {
	panic("unimplemented")
}

// UpdateUser implements [UserService].
func (u *UserServiceImpl) UpdateUser(id int, userReq *models.User) (*dto.UserResponse, error) {
	panic("unimplemented")
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &UserServiceImpl{
		UserRepo: userRepo,
	}
}
