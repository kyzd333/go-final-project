package server

import (
	"net/http"
	"os"

	"github.com/kyzd333/todo/pkg/api"
)

func Run() {
	api.Init()
}

func StartServer() {
	port := ":7540"
	value, exists := os.LookupEnv("TODO_PORT")
	if exists {
		port = value
	}

	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	err := http.ListenAndServe(port, nil)
	if err != nil {
		panic(err)
	}
}
