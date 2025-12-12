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
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
		return
	}

	if err = json.Unmarshal(buffer.Bytes(), task); err != nil {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
		return
	}

	if task.Title == "" {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: ErrEmptyTitle.Error(),
		})
		return
	}

	err = checkDate(task)
	if err != nil {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
		return
	}

	err = db.UpdateTask(task)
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
