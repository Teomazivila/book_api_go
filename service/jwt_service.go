package service

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

type jwtCustomClaim struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type jwtService struct {
	secretKey string
	issuer    string
}

func CreateToken(ID uint64) (string, error) {
	UserID := strconv.FormatUint(ID, 10)
	claims := &jwtCustomClaim{
		UserID,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
			Issuer:    "ISSUER BOOK API",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}
	signature := os.Getenv("JWT_SECRET")

	t, err := token.SignedString([]byte(signature))
	return t, err
}

func ValidateToken(token string) (*jwt.Token, error) {
	token = strings.Replace(token, "Bearer ", "", -1)
	return jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token")
		}

		err := godotenv.Load()
		if err != nil {
			panic("Error loading .env file")
		}
		signature := os.Getenv("JWT_SECRET")
		return []byte(signature), nil
	})
}
