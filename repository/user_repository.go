package repository

import (
	"bookapi/config"
	"bookapi/entity"
	"errors"

	"gorm.io/gorm"
)

func GetAllUsers() []entity.User {
	var users []entity.User
	config.Db.Find(&users)

	return users
}

func Register(user entity.User) (entity.User, error) {
	if err := config.Db.Save(&user).Error; err != nil {
		return user, errors.New("user could not be registered")
	}
	config.Db.First(&user, user.ID)

	return user, nil
}

func Profile(userID uint64) (entity.User, error) {
	var user entity.User
	config.Db.First(&user, userID)
	if user.ID != 0 {
		return user, nil
	}

	return user, errors.New("user does not exist")
}

// UpdateProfile uses Updates so empty optional fields (password, profile_picture) keep their current value.
func UpdateProfile(user entity.User) (entity.User, error) {
	if _, err := Profile(user.ID); err != nil {
		return user, err
	}
	if err := config.Db.Model(&user).Updates(user).Error; err != nil {
		return user, errors.New("user could not be updated")
	}
	return Profile(user.ID)
}

// DeleteAccount removes the user's books first: the books.user_id foreign key has no ON DELETE CASCADE.
func DeleteAccount(userID uint64) error {
	if _, err := Profile(userID); err != nil {
		return err
	}
	return config.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&entity.Book{}).Error; err != nil {
			return err
		}
		return tx.Delete(&entity.User{}, userID).Error
	})
}
