package main

import (
	"fmt"

	"github.com/kyzd333/todo/pkg/db"
	"github.com/kyzd333/todo/pkg/server"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.DB.Close()

	server.Run()

	server.StartServer()
}
