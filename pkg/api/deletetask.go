package api

import (
	"net/http"

	"github.com/kyzd333/todo/pkg/db"
)

func deleteTaskHandler(res http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: "empty id",
		})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
		return
	}

	writeJson(res, struct{}{})
}
