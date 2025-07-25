/*package services

import (




	"github.com/google/uuid"
	"hc-api-user-service/repository"
	userModel "hc-commons/user_model"
	"time"
)

type RegisterUserInput struct {
	Name    string
	Email   string
	Role    string
	Project string
	Place   string
}

func CreateUser(input userModel.RegisterUserInput) (string, error) {
	user := userModel.User{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Email:       input.Email,
		Project:     input.Project,
		Place:       input.Place,
		PasswordSet: false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repository.SaveUser(user)
	if err != nil {
		return "", err
	}

	return user.ID, nil
}*/

package services

import (
	"fmt"
	"github.com/google/uuid"
	"hc-api-user-service/repository"
	"hc-api-user-service/repository/interfaces"
	userModel "hc-commons/user_model"
	errorUtils "hc-utilities/errorUtil"
	utils "hc-utilities/utils"
	"log"
	"time"
)

type UserService struct {
	UserRepo interfaces.IUserRepository
}

func NewUserService() *UserService {
	return &UserService{
		UserRepo: repository.NewUserRepository(),
	}
}

func (s *UserService) CheckEmailExist(email string) (userModel.CheckEmailResponse, error) {
	var response userModel.CheckEmailResponse
	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return response, err
	}
	if user.ID != "" {
		response.IsExist = true
	}
	return response, nil
}

func (s *UserService) Register(input userModel.RegisterUserInput) (error, errorUtils.ApplMessage) {
	var responseErr errorUtils.ApplMessage
	// check if email already exists
	userData, err := s.UserRepo.FindByEmail(input.Email)
	if err != nil {
		return err, responseErr
	}
	if userData.Email != "" {
		log.Fatal("Email already registered")
		responseErr.Code = ""
		return err, responseErr
		// construct the error mesg
	}

	hashedPwd, err := utils.HashPassword(input.Password)
	if err != nil {
		return fmt.Errorf("unable to hash password: %w", err), responseErr
	}
	now := time.Now().UnixMilli()
	user := userModel.User{
		ID:        uuid.New().String(),
		Email:     input.Email,
		Name:      input.Name,
		Password:  hashedPwd,
		CreatedAt: now,
		UpdatedAt: now,
	}
	err = s.UserRepo.CreateUser(user)
	if err != nil {
		log.Fatal("error while creating the user : ", err)
		return err, responseErr
	}
	return nil, responseErr
}
