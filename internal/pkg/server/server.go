package server

import (
	"fmt"
	"net/http"
	"os"
)

func ServerRun() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	fmt.Printf("Сервер запущен на http://localhost:%s\n", port)
	error := http.ListenAndServe(":"+port, nil)
	if error != nil {
		panic(error)
	}
}
