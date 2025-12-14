package api

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/kyzd333/todo/pkg/db"
)

func updateTaskHandler(res http.ResponseWriter, req *http.Request) {
	task := new(db.Task)
	buffer := bytes.Buffer{}

	_, err := buffer.ReadFrom(req.Body)
	defer req.Body.Close()

	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	if err = json.Unmarshal(buffer.Bytes(), task); err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	if task.Title == "" {
		writeJsonErr(res, ErrEmptyTitle.Error(),
			http.StatusInternalServerError)
		return
	}

	err = checkDate(task)
	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	err = db.UpdateTask(task)
	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(res, struct{}{})
}
