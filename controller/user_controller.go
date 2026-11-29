package controller

import (
	"bookapi/dto"
	"bookapi/service"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAllUsers(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "select users",
		"users":   service.GetAllUsers(),
	})
}

func Register(c *gin.Context) {
	var registerDTO dto.RegisterDTO
	err := c.ShouldBind(&registerDTO)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "error",
			"error":   err.Error(),
		})
		return
	}

	user, err := service.Register(registerDTO)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "error",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "register user",
		"user":    user,
	})
}

func Profile(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if !isAccountOwner(c, userID) {
		return
	}

	user, err := service.Profile(userID)
	if err != nil {
		c.JSON(404, gin.H{
			"message": "error",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "select user",
		"user":    user,
	})
}

func UpdateProfile(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if !isAccountOwner(c, userID) {
		return
	}

	var userDTO dto.UserUpdateDTO
	err := c.ShouldBind(&userDTO)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "error",
			"error":   err.Error(),
		})
		return
	}
	userDTO.ID = userID

	user, err := service.UpdateProfile(userDTO)
	if err != nil {
		status := 400
		if errors.Is(err, service.ErrUserNotFound) {
			status = 404
		}
		c.JSON(status, gin.H{
			"message": "error",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "update user",
		"user":    user,
	})
}

func DeleteAccount(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if !isAccountOwner(c, userID) {
		return
	}

	err := service.DeleteAccount(userID)
	if err != nil {
		status := 500
		if errors.Is(err, service.ErrUserNotFound) {
			status = 404
		}
		c.JSON(status, gin.H{
			"message": "error",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "user deleted",
	})
}

// isAccountOwner compares the user_id from the JWT with the :id in the URL.
func isAccountOwner(c *gin.Context, userID uint64) bool {
	tokenUserID, _ := strconv.ParseUint(c.GetString("user_id"), 10, 64)
	if tokenUserID != userID {
		c.JSON(401, gin.H{
			"message": "you do not have the permission - you are not the owner of this account",
		})
		return false
	}
	return true
}
