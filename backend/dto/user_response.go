package dto

import "kominfo_it/models"

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"name"`
	Email    string `json:"email"`
}

func ToUserResponse(userModel *models.User) *UserResponse {
	return &UserResponse{
		ID:       userModel.ID,
		Username: userModel.Username,
		Email:    userModel.Email,
	}
}

type LoginResponse struct {
	Token string `json:"token"`
}

func ToLoginResponse(token string) *LoginResponse {
	return &LoginResponse{
		Token: token,
	}
}
