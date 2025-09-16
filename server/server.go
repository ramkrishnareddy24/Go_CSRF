package server

import (
	"log"
	"net/http"

	"github.com/ramkrishnareddy24/Go_CSRF/server/middleware"
)

func StartServer(hostname, port string) error {
	host := hostname + ":" + port

	log.Printf("Starting server at %s\n", host)
	handler := middleware.NewHandler()

	http.Handle("/", handler)
	return http.ListenAndServe(host,nil)
}

