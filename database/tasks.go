package database

import (
	"fmt"

	_ "modernc.org/sqlite"

	"github.com/alx-b/task-board/logic"
)

// func (db *DB) GetProjects() []string {
// 	rows, err := db.conn.Query("SELECT project FROM tasks group by project")

// 	if err != nil {
// 	}

// 	defer rows.Close()

// 	projects := []string{}

// 	for rows.Next() {
// 		project := ""
// 		rows.Scan(
// 			&project,
// 		)
// 		projects = append(projects, project)
// 	}

// 	return projects
// }

func (db *DB) GetTask(id int) logic.Task {
	rows, err := db.conn.Query("SELECT id, name, description, status, project, insertDate FROM tasks WHERE id=?", id)
	if err != nil {
		fmt.Println("error: GetTask(id): ", err)
	}
	defer rows.Close()

	task := logic.Task{}

	for rows.Next() {
		err := rows.Scan(
			&task.Id,
			&task.Name,
			&task.Description,
			&task.Status,
			&task.Project,
			&task.InsertDate,
		)
		if err != nil {
			fmt.Println("error: Get(int) rows.Scan: ", err)
		}
	}

	return task
}

func (db *DB) GetTasks(project string) []logic.Task {
	rows, err := db.conn.Query("SELECT id, name, description, status, project, insertDate FROM tasks WHERE project=?", project)
	// rows, err := db.conn.Query("SELECT * FROM tasks JOIN projects ON tasks.project = projects.name WHERE project=?", project)

	if err != nil {
		fmt.Println("error: Get(string): ", err)
	}

	defer rows.Close()

	tasks := []logic.Task{}

	for rows.Next() {
		task := logic.Task{}
		err := rows.Scan(
			&task.Id,
			&task.Name,
			&task.Description,
			&task.Status,
			&task.Project,
			&task.InsertDate,
		)
		if err != nil {
			fmt.Println("error: Get(string) rows.Scan: ", err)
		}
		tasks = append(tasks, task)
	}

	return tasks
}

func (db *DB) AddTask(task logic.Task) error {
	result, err := db.conn.Exec(
		"INSERT INTO tasks (name, description, status, project, insertDate) VALUES (?,?,?,?,?)",
		task.Name,
		task.Description,
		task.Status,
		task.Project,
		task.InsertDate,
	)

	if err != nil {
		return err
	}

	_, err = result.LastInsertId()

	if err != nil {
		return fmt.Errorf("Could not retrieve last inserted id: %w", err)
	}

	return nil
}

func (db *DB) DeleteTask(id int) error {
	result, err := db.conn.Exec("DELETE FROM tasks WHERE id=?", id)

	if err != nil {
		return err
	}

	_, err = result.RowsAffected()

	if err != nil {
		return err
	}

	return nil
}

func (db *DB) UpdateTask(task logic.Task) error {
	result, err := db.conn.Exec("UPDATE tasks SET name=?, description=?, status=?, project=? WHERE id=?", task.Name, task.Description, task.Status, task.Project, task.Id)

	if err != nil {
		return err
	}
	_, err = result.LastInsertId()

	if err != nil {
		return fmt.Errorf("Could not retrieve last inserted id: %w", err)
	}

	return nil
}
