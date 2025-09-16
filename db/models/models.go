package models

import (
	"time"
	"github.com/ramkrishnareddy24/Go_CSRF/utils/randomstrings"
	"github.com/dgrijalva/jwt-go"
	jwt "github.com/dgrijalva/jwt-go"
)

type User struct {
	Username, PasswordHas, Role string
}

type TokenClaims struct {
	jwt.StandardClaims
	Role string `json:"role"`
	Csrf string `json:"csrf"`
}


const RefreshTokensValidTime = time.Hour * 72
const AuthTokensValidTime = time.Minute * 15

func GenerateCSRFSecret() (string, error) {
	return randomstrings.GenerateRandomString(32)
}