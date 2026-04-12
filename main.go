package main

import (
	"log"
	"net/http"
	"os"
	"project/internal/pkg/api"
	"project/internal/pkg/db"
	"project/internal/pkg/server"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
		return
	}
	source := os.Getenv("DB_SOURCE")
	err = db.Init(source)
	if err != nil {
		log.Fatal(err)
		return
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir("web")))

	http.HandleFunc("/js/scripts.min.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/js/scripts.min.js")
	})

	http.HandleFunc("/css/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/css/style.css")
	})

	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/favicon.ico")
	})

	server.ServerRun()
}
