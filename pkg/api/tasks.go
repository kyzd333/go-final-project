package api

import (
	"net/http"

	"github.com/kyzd333/todo/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Method Not Allowed", http.StatusMethodNotAllowed)
	}

	tasks, err := db.Tasks(50, req.URL.Query().Get("search"))
	if err != nil {
		writeJsonErr(res, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(res, TasksResp{
		Tasks: tasks,
	})
}
