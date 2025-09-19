package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	if DB == nil {
		return 0, fmt.Errorf("database is not initialized")
	}

	query := `INSERT INTO scheduler(date,title,comment,repeat) VALUES (?,?,?,?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func Tasks(limit int) ([]*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	rows, err := DB.Query(
		`SELECT id, date, title, comment, repeat
		 FROM scheduler
		 ORDER BY date ASC
		 LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("error with select tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		t := &Task{}
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, fmt.Errorf("error with scan task: %w", err)
		}
		tasks = append(tasks, t)
	}

	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	t := &Task{}
	err := DB.QueryRow(
		`SELECT id, date, title, comment, repeat
		 FROM scheduler
		 WHERE id = ?`,
		id,
	).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, fmt.Errorf("error with get task: %w", err)
	}

	return t, nil
}

func UpdateTask(task *Task) error {
	if DB == nil {
		return fmt.Errorf("database is not initialized")
	}

	res, err := DB.Exec(
		`UPDATE scheduler 
		 SET date = ?, title = ?, comment = ?, repeat = ?
		 WHERE id = ?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID,
	)
	if err != nil {
		return fmt.Errorf("error updating task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking affected rows: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func DeleteTask(id string) error {
	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func UpdateDate(next string, id string) error {
	_, err := DB.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, id)
	return err
}
