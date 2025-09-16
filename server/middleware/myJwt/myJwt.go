package myJwt

import (
	"io/ioutil"

	"github.com/dgrijalva/jwt-go"
	// Import the models package if it exists and provides GenerateCSRFSecret
	"github.com/ramkrishnareddy24/Go_CSRF/db/models"
)

const (
	privateKeyPath = "keys/app.rsa"     // openssl genrsa -out app.rsa 2048
	publicKeyPath  = "keys/app.rsa.pub" // openssl rsa -in app.rsa -pubout > app.rsa.pub

)

func InitJWT() error {
	signBytes, err := ioutil.ReadFile(privateKeyPath)
	if err != nil {
		return err
	}

	signKey, err := jwt.ParseRSAPrivateKeyFromPEM(signBytes)
	if err != nil {
		return err
	}

	verifyBytes, err := ioutil.ReadFile(publicKeyPath)
	if err != nil {
		return err
	}

	verifyKey, err := jwt.ParseRSAPublicKeyFromPEM(verifyBytes)
	if err != nil {
		return err
	}
	return nil
}

func CreateNewTokens(uuid string,role string)(authTokenString string, refreshTokenString string, csrfSecret string, err error) {
	//generating csrf secret
	csrfSecret,err = models.GenerateCSRFSecret()
	if err != nil {
		return
	}
	//generating auth token
	//generating refresh token
}

func CheckAndRefreshTokens() {

}

func createAuthTokenString() {

}

func createRefreshTokenString() {

}

func updateRefreshTokenExp() {

}

func updateAuthTokenString() {

}

func RevokeRefreshToken() {

}

func updateRefreshTokenCSRF() {
}

func GrabUUID() {

}
