package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/kyzd333/todo/pkg/db"
)

var (
	ErrEmptyTitle = errors.New("empty title")
)

func addTaskHandler(res http.ResponseWriter, req *http.Request) {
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
		writeJsonErr(res, ErrEmptyTitle.Error(), http.StatusInternalServerError)
		return
	}

	err = checkDate(task)
	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := db.AddTask(task)
	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(res, struct {
		ID int64 `json:"id"`
	}{
		ID: id,
	})
}

func checkDate(task *db.Task) error {
	now := time.Now().Truncate(24 * time.Hour)

	if task.Date == "" {
		task.Date = now.Format(LAYOUT)
	}

	date, err := time.Parse("20060102", task.Date)
	if err != nil {
		return err
	}

	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if afterNow(now, date) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format("20060102")
		} else {
			task.Date = next
		}
	}

	return nil
}
