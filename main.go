package main

import (
	"log"
	"net/http"

	"github.com/luzhkovn/go-final-project/pkg/api"
	"github.com/luzhkovn/go-final-project/pkg/db"
)

const webDir = "./web"

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Println("Сервер запущен на http://localhost:7540")

	if err := http.ListenAndServe(":7540", nil); err != nil {
		log.Fatal(err)
	}
}
