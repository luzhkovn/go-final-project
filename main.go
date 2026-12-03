package main

import (
	"log"
	"net/http"
)

const webDir = "./web"

func main() {
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Println("Сервер запущен на http://localhost:7540")

	if err := http.ListenAndServe(":7540", nil); err != nil {
		log.Fatal(err)
	}
}
