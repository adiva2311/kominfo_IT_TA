package controllers

import (
	"kominfo_it/dto"
	"kominfo_it/models"
	"kominfo_it/repositories"
	"kominfo_it/services"
	"net/http"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type UserController interface {
	Register(c *echo.Context) error
	Login(c *echo.Context) error
	UpdateUser(c *echo.Context) error
	GetAllUsers(c *echo.Context) error
	DeleteUser(c *echo.Context) error
}

type UserControllerImpl struct {
	UserService services.UserService
}

// Login implements [UserController].
func (u *UserControllerImpl) Login(c *echo.Context) error {
	userPayload := new(dto.LoginRequest)
	err := c.Bind(userPayload)
	if err != nil {
		return err
	}

	result, err := u.UserService.Login(&dto.LoginRequest{
		Email:    userPayload.Email,
		Password: userPayload.Password,
	})
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse{
			Status:  http.StatusBadRequest,
			Message: "Gagal login: " + err.Error(),
			Data:    nil,
		})
	}

	apiResponse := dto.ApiResponse{
		Status:  http.StatusOK,
		Message: "Berhasil login",
		Data:    result,
	}

	return c.JSON(http.StatusOK, apiResponse)
}

// CreateUser implements [UserController].
func (u *UserControllerImpl) Register(c *echo.Context) error {
	userPayload := new(models.User)
	err := c.Bind(userPayload)
	if err != nil {
		return err
	}

	result, err := u.UserService.CreateUser(&models.User{
		Username: userPayload.Username,
		Email:    userPayload.Email,
		Password: userPayload.Password,
	})

	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse{
			Status:  http.StatusBadRequest,
			Message: "Gagal register: " + err.Error(),
			Data:    nil,
		})
	}

	apiResponse := dto.ApiResponse{
		Status:  http.StatusCreated,
		Message: "Berhasil register",
		Data:    result,
	}

	return c.JSON(http.StatusCreated, apiResponse)
}

// DeleteUser implements [UserController].
func (u *UserControllerImpl) DeleteUser(c *echo.Context) error {
	panic("unimplemented")
}

// GetAllUsers implements [UserController].
func (u *UserControllerImpl) GetAllUsers(c *echo.Context) error {
	panic("unimplemented")
}

// UpdateUser implements [UserController].
func (u *UserControllerImpl) UpdateUser(c *echo.Context) error {
	panic("unimplemented")
}

func NewUserController(db *gorm.DB) UserController {
	userService := services.NewUserService(repositories.NewUserRepository(db))
	return &UserControllerImpl{
		UserService: userService,
	}
}
