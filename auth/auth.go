package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/minhvu06/inventory-common/config"
)

var jwtSecret []byte

func InitJWT(c config.Config) {
	jwtSecret = []byte(c.JWT.Secret)
}

func GetSecret() []byte {
	return jwtSecret
}

func GenerateToken(userId string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userId,
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}
