package service

import (
	"bookapi/dto"
	"bookapi/entity"
	"bookapi/repository"
	"errors"

	"github.com/mashingan/smapping"
	"golang.org/x/crypto/bcrypt"
)

var ErrUserNotFound = errors.New("user does not exist")

func GetAllUsers() []dto.UserResponseDTO {
	users := []dto.UserResponseDTO{}
	for _, user := range repository.GetAllUsers() {
		users = append(users, dto.UserResponseDTO{ID: user.ID, Name: user.Name, Email: user.Email})
	}
	return users
}

func Register(registerDTO dto.RegisterDTO) (dto.UserProfileDTO, error) {
	user := entity.User{}
	userResponse := dto.UserProfileDTO{}

	if err := smapping.FillStruct(&user, smapping.MapFields(&registerDTO)); err != nil {
		return userResponse, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return userResponse, errors.New("user could not be registered")
	}
	user.Password = string(hash)

	user, err = repository.Register(user)
	if err != nil {
		return userResponse, err
	}

	err = smapping.FillStruct(&userResponse, smapping.MapFields(&user))
	return userResponse, err
}

func Profile(userID uint64) (dto.UserProfileDTO, error) {
	userResponse := dto.UserProfileDTO{}

	user, err := repository.Profile(userID)
	if err != nil {
		return userResponse, ErrUserNotFound
	}

	err = smapping.FillStruct(&userResponse, smapping.MapFields(&user))
	return userResponse, err
}

func UpdateProfile(userDTO dto.UserUpdateDTO) (dto.UserProfileDTO, error) {
	user := entity.User{}
	userResponse := dto.UserProfileDTO{}

	if err := smapping.FillStruct(&user, smapping.MapFields(&userDTO)); err != nil {
		return userResponse, err
	}

	if _, err := repository.Profile(user.ID); err != nil {
		return userResponse, ErrUserNotFound
	}

	if user.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return userResponse, errors.New("user could not be updated")
		}
		user.Password = string(hash)
	}

	user, err := repository.UpdateProfile(user)
	if err != nil {
		return userResponse, err
	}

	err = smapping.FillStruct(&userResponse, smapping.MapFields(&user))
	return userResponse, err
}

func DeleteAccount(userID uint64) error {
	if _, err := repository.Profile(userID); err != nil {
		return ErrUserNotFound
	}
	if err := repository.DeleteAccount(userID); err != nil {
		return errors.New("user could not be deleted")
	}
	return nil
}
