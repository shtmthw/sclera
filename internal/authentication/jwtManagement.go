package authentication

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrMissingJWTSecret = errors.New("JWT_SECRET is not set")

// jwtSecret reads the signing key on use instead of in a package variable,
// because package variables are set before main() loads the .env file.
// An empty key is rejected, as anyone could forge tokens signed with it.
func jwtSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, ErrMissingJWTSecret
	}

	return []byte(secret), nil
}

func CreateToken(userID int) (string, error) {
	secretKey, err := jwtSecret()
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"userID": userID,
			"exp":    time.Now().Add(time.Hour * 168).Unix(),
		})

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func VerifyToken(tokenString string) (int, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret()
	})

	if err != nil {
		return 0, err
	}

	if !token.Valid {
		return 0, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fmt.Errorf("invalid map")
	}

	idFloat, ok := claims["userID"].(float64) //should be float as jwt MapClaims encodes given int into json as float values.
	if !ok {
		return 0, fmt.Errorf("userID doesnt exist")
	}
	userID := int(idFloat)

	return userID, nil
}
