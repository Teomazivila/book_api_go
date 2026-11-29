package repository

import (
	"bookapi/config"
	"bookapi/dto"
	"bookapi/entity"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func Login(loginDTO dto.LoginDTO) (uint64, error) {
	var user entity.User
	invalid := errors.New("invalid email or password")

	if err := config.Db.Where("email = ?", loginDTO.Email).First(&user).Error; err != nil {
		return 0, invalid
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginDTO.Password)); err != nil {
		return 0, invalid
	}
	return user.ID, nil
}
