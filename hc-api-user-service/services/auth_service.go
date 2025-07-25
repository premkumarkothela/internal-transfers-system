package services

import (
	"errors"
	"fmt"
	"hc-api-user-service/repository"
	"hc-api-user-service/repository/interfaces"
	userModel "hc-commons/user_model"
	"hc-utilities/middleware"
	"hc-utilities/utils"
)

type AuthService struct {
	repo interfaces.IUserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{repo: repository.NewUserRepository()}
}

func (s *AuthService) Login(loginReq userModel.LoginRequest) (userModel.LoginResponse, error) {
	var loginResp userModel.LoginResponse
	user, err := s.repo.FindByEmail(loginReq.Email)

	if err != nil {
		fmt.Println("failed to find user by email ", err)
		return loginResp, err
	}
	if user.ID == "" {
		fmt.Println("user not found ", err)
		return loginResp, errors.New("user not found")
	}

	if !utils.ComparePasswords(user.Password, loginReq.Password) {
		fmt.Println("Password is not Matched ", err)
		return loginResp, errors.New("invalid credentials")
	}

	accessToken, err := middleware.GenerateAccessToken(user.ID)
	if err != nil {
		return loginResp, err
	}

	refreshToken, err := middleware.GenerateRefreshToken(user.ID)
	if err != nil {
		return loginResp, err
	}
	loginResp.AccessToken = accessToken
	loginResp.Email = user.Email
	loginResp.UserID = user.ID
	loginResp.RefreshToken = refreshToken
	loginResp.Name = user.Name

	return loginResp, nil
}
