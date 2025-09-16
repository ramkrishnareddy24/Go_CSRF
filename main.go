package main

import (
	"log"

	"github.com/dgrijalva/jwt-go"
	_ "github.com/ramkrishnareddy24/Go_CSRF/db"
	db "github.com/ramkrishnareddy24/Go_CSRF/db"
	"github.com/ramkrishnareddy24/Go_CSRF/server"
)

var host = "localhost"
var port = "9000"

func main() {
	db.InitDB()

	// Declare and initialize myJwt variable
	var myJwt = &jwt.StandardClaims{} // Replace with the correct type if needed

	jwtErr := myJwt.InitJWT()
	if jwtErr != nil {
		log.Println("Error initializing JWT:", jwtErr)
		log.Fatal(jwtErr)
	}

	serverErr := server.StartServer(host, port)
	if serverErr != nil {
		log.Println("Error starting server:", serverErr)
		log.Fatal(jwtErr)
	}

}