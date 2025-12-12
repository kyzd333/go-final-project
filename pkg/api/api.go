package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kyzd333/todo/pkg/db"
)

const (
	LAYOUT = "20060102"
	SECRET = "secret"
)

func Init() {
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/task", auth(taskHandler))
	http.HandleFunc("/api/tasks", auth(tasksHandler))
	http.HandleFunc("/api/task/done", auth(taskDoneHandler))
	http.HandleFunc("/api/signin", signInHandler)
}

func nextDateHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "allowed method: GET", http.StatusMethodNotAllowed)
		return
	}
	nowStr := req.FormValue("now")
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	}
	now, err := time.Parse(LAYOUT, nowStr)
	if err != nil {
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte(err.Error()))
		return
	}
	date := req.FormValue("date")
	repeat := req.FormValue("repeat")

	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte(err.Error()))
		return
	}

	res.WriteHeader(http.StatusOK)
	res.Write([]byte(nextDate))
}

func taskHandler(res http.ResponseWriter, req *http.Request) {
	switch req.Method {

	case http.MethodGet:
		getTaskHandler(res, req)

	case http.MethodPost:
		addTaskHandler(res, req)

	case http.MethodPut:
		updateTaskHandler(res, req)

	case http.MethodDelete:
		deleteTaskHandler(res, req)
	}
}

func taskDoneHandler(res http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: "empty id",
		})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
		return
	}

	if task.Repeat != "" {
		nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJson(res, struct {
				Error string `json:"error"`
			}{
				Error: err.Error(),
			})
			return
		}

		task.Date = nextDate
		err = db.UpdateTask(task)
		if err != nil {
			writeJson(res, struct {
				Error string `json:"error"`
			}{
				Error: err.Error(),
			})
			return
		}
	} else {
		err = db.DeleteTask(id)
		if err != nil {
			writeJson(res, struct {
				Error string `json:"error"`
			}{
				Error: err.Error(),
			})
			return
		}
	}

	writeJson(res, struct{}{})
}

func signInHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: "method not allowed",
		})
		return
	}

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

	data := struct {
		Password string `json:"password"`
	}{}
	if err = json.Unmarshal(buffer.Bytes(), &data); err != nil {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
		return
	}

	passVar, ok := os.LookupEnv("TODO_PASSWORD")
	if !ok {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: "var TODO_PASSWORD not exist",
		})
		return
	}
	if passVar == "" {
		writeJson(res, struct {
			Error string `json:"error"`
		}{
			Error: "empty var TODO_PASSWORD",
		})
		return
	}

	if data.Password == os.Getenv("TODO_PASSWORD") {
		jwtToken := jwt.New(jwt.SigningMethodHS256)

		signedToken, err := jwtToken.SignedString([]byte(SECRET))
		if err != nil {
			writeJson(res, struct {
				Error string `json:"error"`
			}{
				Error: err.Error(),
			})
			return
		}

		writeJson(res, struct {
			Token string `json:"token"`
		}{
			Token: signedToken,
		})
		return
	}

	writeJson(res, struct {
		Error string `json:"error"`
	}{
		Error: "invalid password",
	})
}

func writeJson(res http.ResponseWriter, data any) {
	responseData, err := json.Marshal(data)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}
	res.Header().Set("Content-Type", "application/json; charset=UTF-8")
	res.Write(responseData)
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		pass, ok := os.LookupEnv("TODO_PASSWORD")
		if !ok {
			http.Error(res, "Authentification failed", http.StatusUnauthorized)
			return
		}
		if len(pass) > 0 {
			var token string
			cookie, err := req.Cookie("token")
			if err == nil {
				token = cookie.Value
			}

			parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
				return []byte(SECRET), nil
			})
			if err != nil {
				http.Error(res, "Authentification failed", http.StatusUnauthorized)
				return
			}
			if !parsedToken.Valid {
				http.Error(res, "Authentification required", http.StatusUnauthorized)
				return
			}
		} else {
			http.Error(res, "Authentification failed", http.StatusUnauthorized)
			return
		}
		next(res, req)
	})
}
