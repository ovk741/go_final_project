package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

const defaultPort = "7540"
const webDir = "./web"

func Start() {

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	port := defaultPort
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	addr := ":" + port
	fmt.Printf("Сервер запущен на http://localhost%s ...\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
