package repository

import (
	"errors"
	"hc-api-user-service/repository/interfaces"
	userModel "hc-commons/user_model"
	"hc-utilities/config"

	"gorm.io/gorm"
)

type UserRepo struct{}

func NewUserRepository() interfaces.IUserRepository {
	return &UserRepo{}
}
func (r *UserRepo) FindByEmail(email string) (userModel.User, error) {
	var user userModel.User
	err := config.DB.Where("email = ?", email).First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Custom handling for "not found"
			return userModel.User{}, nil // or return a specific error
		}
		return userModel.User{}, err // Other DB errors
	}

	return user, nil
}

func (r *UserRepo) CreateUser(user userModel.User) error {

	return config.DB.Create(&user).Error

}
