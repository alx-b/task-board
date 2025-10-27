package database

import (
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/alx-b/task-board/logic"
)

func (db *DB) AddProject(project logic.Project) error {
	result, err := db.conn.Exec(
		"INSERT INTO projects (name, possibleStatuses, insertDate) VALUES (?,?,?)",
		project.Name,
		strings.Join(project.Statuses, ","),
		project.InsertDate,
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

func (db *DB) DeleteProject(name string) error {
	result, err := db.conn.Exec("DELETE FROM projects WHERE name=?", name)

	if err != nil {
		return err
	}

	_, err = result.RowsAffected()

	if err != nil {
		return err
	}

	return nil
}

func (db *DB) GetProjects() []logic.Project {
	rows, err := db.conn.Query("SELECT * FROM projects")

	if err != nil {
		fmt.Println("error: GetProjects(): ", err)
	}

	defer rows.Close()

	projects := []logic.Project{}

	for rows.Next() {
		project := struct {
			Id         int
			Name       string
			Statuses   string
			InsertDate string
		}{}
		err := rows.Scan(
			&project.Id,
			&project.Name,
			&project.InsertDate,
			&project.Statuses,
		)

		if err != nil {
			fmt.Println("error: GetProjects() rows.Scan: ", err)
		}
		newProject := logic.Project{
			Id:         project.Id,
			Name:       project.Name,
			Statuses:   strings.Split(project.Statuses, ","),
			InsertDate: project.InsertDate,
		}
		projects = append(projects, newProject)
	}

	return projects
}

func (db *DB) GetProject(name string) logic.Project {
	rows, err := db.conn.Query("SELECT id, name, possibleStatuses, insertDate FROM projects WHERE name=?", name)

	if err != nil {
		fmt.Println("error: GetProject(): ", err)
	}

	defer rows.Close()

	project := logic.Project{}

	for rows.Next() {
		newProject := struct {
			Id         int
			Name       string
			Statuses   string
			InsertDate string
		}{}
		err := rows.Scan(
			&newProject.Id,
			&newProject.Name,
			&newProject.Statuses,
			&newProject.InsertDate,
		)

		if err != nil {
			fmt.Println("error: GetProject() rows.Scan: ", err)
		}
		project = logic.Project{
			Id:         newProject.Id,
			Name:       newProject.Name,
			Statuses:   strings.Split(newProject.Statuses, ","),
			InsertDate: newProject.InsertDate,
		}
	}

	return project
}

func (db *DB) UpdateProject(project logic.Project, name string) error {
	result, err := db.conn.Exec(
		"UPDATE projects SET name=?, possibleStatuses=?, insertDate=? WHERE name=?",
		project.Name,
		strings.Join(project.Statuses, ","),
		project.InsertDate,
		name,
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
