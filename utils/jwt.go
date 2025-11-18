package utils

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	UserName string `json:"user_name"`
	jwt.RegisteredClaims
}

func GetServiceKey() []byte {
	s := os.Getenv("JWT_SECRET") // lôi ko lay duoc key
	if s == "" {
		s = "9IIt49QHfQduoXVP49MtXw75RWAjJ7xV5micbw9hPUA="
	}
	return []byte(s)
}
func GetExpiryHours() time.Duration {
	h := 20
	if v := os.Getenv("JWT_EXPIRE_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err != nil {
			h = n
		}
	}
	return time.Duration(h) * time.Hour
}
func GenerateToken(userID uint, userName string) (string, error) {
	claims := CustomClaims{
		UserID:   userID,
		UserName: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprint(userID),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(GetExpiryHours())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	k := GetServiceKey()
	signed, err := t.SignedString(k)
	if err != nil {
		return "", err
	}
	return signed, nil
}
func ParseToken(tokenStr string) (*CustomClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("token is empty")
	}

	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(t *jwt.Token) (any, error) {
		if _, oke := t.Method.(*jwt.SigningMethodHMAC); !oke {
			return nil, fmt.Errorf("unexpected method signing")
		}
		return GetServiceKey(), nil
	})
	if err != nil {
		return nil, err
	}
	Claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return Claims, nil
}
