package api

import (
	"net/http"

	"github.com/kyzd333/todo/pkg/db"
)

func deleteTaskHandler(res http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		writeJsonErr(res, "empty id", http.StatusInternalServerError)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(res, struct{}{})
}
