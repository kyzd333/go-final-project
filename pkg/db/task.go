package db

import (
	"database/sql"
	"fmt"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const (
	MODE_DEFAULT = iota
	MODE_SEARCH_BY_TITLE_OR_COMM
	MODE_SEARCH_BY_DATE
)

func AddTask(task *Task) (int64, error) {
	query := "INSERT INTO scheduler (date, title, comment, repeat) " +
		"VALUES (:date, :title, :comment, :repeat)"

	res, err := DB.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func GetTask(id string) (*Task, error) {
	task := new(Task)

	err := DB.QueryRow(
		"SELECT id, title, date, comment, repeat "+
			"FROM scheduler WHERE id = :id", sql.Named("id", id)).
		Scan(
			&task.ID,
			&task.Title,
			&task.Date,
			&task.Comment,
			&task.Repeat,
		)
	if err != nil {
		return &Task{}, err
	}

	return task, nil
}

func UpdateTask(task *Task) error {
	query := "UPDATE scheduler " +
		"SET date = :date, title = :title, " +
		"comment = :comment, repeat = :repeat " +
		"WHERE id = :id"

	res, err := DB.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID))
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func DeleteTask(id string) error {
	res, err := DB.Exec("DELETE FROM scheduler "+
		"WHERE id = :id", sql.Named("id", id))
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func Tasks(limit int, search string) ([]*Task, error) {
	mode := MODE_DEFAULT
	if search != "" {
		mode = MODE_SEARCH_BY_TITLE_OR_COMM

		parsed, err := time.Parse("02.01.2006", search)
		if err == nil {
			mode = MODE_SEARCH_BY_DATE
			search = parsed.Format("20060102")
		}
	}

	var rows *sql.Rows
	var err error
	switch mode {

	case MODE_DEFAULT:
		rows, err = DB.Query("SELECT id, date, title, comment, repeat "+
			"FROM scheduler ORDER BY date ASC "+
			"LIMIT :limit", sql.Named("limit", limit))

	case MODE_SEARCH_BY_TITLE_OR_COMM:
		rows, err = DB.Query("SELECT id, date, title, comment, repeat "+
			"FROM scheduler WHERE title LIKE '%' || :search || '%' "+
			"OR comment LIKE '%' || :search || '%' "+
			"ORDER BY date ASC LIMIT :limit",
			sql.Named("search", search),
			sql.Named("limit", limit))

	case MODE_SEARCH_BY_DATE:
		rows, err = DB.Query("SELECT id, date, title, comment, repeat "+
			"FROM scheduler WHERE date = :date LIMIT :limit",
			sql.Named("date", search),
			sql.Named("limit", limit))
	}

	if err != nil {
		return []*Task{}, err
	}
	defer rows.Close()

	tasks := []*Task{}
	i := 0
	for rows.Next() {
		tasks = append(tasks, new(Task))
		err = rows.Scan(
			&tasks[i].ID,
			&tasks[i].Date,
			&tasks[i].Title,
			&tasks[i].Comment,
			&tasks[i].Repeat,
		)

		if err != nil {
			return []*Task{}, err
		}
		i++
	}
	err = rows.Err()
	if err != nil {
		return []*Task{}, err
	}

	return tasks, nil
}
