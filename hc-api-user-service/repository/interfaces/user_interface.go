package interfaces

import "hc-commons/user_model"

type IUserRepository interface {
	//IsEmailExist(email string) (bool, error)
	FindByEmail(email string) (user_model.User, error)
	CreateUser(user_model.User) error
}
