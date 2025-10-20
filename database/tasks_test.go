package database

import (
	"testing"

	"github.com/alx-b/task-board/logic"
)

func TestAddTask(t *testing.T) {
	task := logic.Task{
		Name:        "my task",
		Description: "ok ok",
		Status:      "to do",
		Project:     "Project #1",
		InsertDate:  "2025-10-11",
	}

	err := db.AddTask(task)

	if err != nil {
		t.Errorf("AddTask: %v", err)
	}
}

func TestGetTask(t *testing.T) {
	task := logic.Task{
		Id:          1,
		Name:        "my task",
		Description: "ok ok",
		Status:      "to do",
		Project:     "Project #1",
		InsertDate:  "2025-10-11",
	}

	got := db.GetTask(1)

	if got.Name != task.Name ||
		got.Description != task.Description ||
		got.Status != task.Status ||
		got.Project != task.Project ||
		got.InsertDate != task.InsertDate {
		t.Errorf("\ngot: %v\nwant: %v", got, task)
	}
}

func TestUpdateTask(t *testing.T) {
	task := logic.Task{
		Id:          1,
		Name:        "my task",
		Description: "new description!",
		Status:      "to do",
		Project:     "Project #1",
		InsertDate:  "2025-10-11",
	}

	err := db.UpdateTask(task)

	if err != nil {
		t.Errorf("UpdateTask: %v", err)
	}
}

func TestGetTaskAfterUpdate(t *testing.T) {
	task := logic.Task{
		Id:          1,
		Name:        "my task",
		Description: "new description!",
		Status:      "to do",
		Project:     "Project #1",
		InsertDate:  "2025-10-11",
	}

	got := db.GetTask(1)

	if got.Name != task.Name ||
		got.Description != task.Description ||
		got.Status != task.Status ||
		got.Project != task.Project ||
		got.InsertDate != task.InsertDate {
		t.Errorf("\ngot: %v\nwant: %v", got, task)
	}
}

func TestDeleteTask(t *testing.T) {
	err := db.DeleteTask(1)

	if err != nil {
		t.Errorf("DeleteTask: %v", err)
	}
}

func TestGetTaskAfterDelete(t *testing.T) {
	task := logic.Task{}

	got := db.GetTask(1)

	if got.Name != task.Name ||
		got.Description != task.Description ||
		got.Status != task.Status ||
		got.Project != task.Project ||
		got.InsertDate != task.InsertDate {
		t.Errorf("\ngot: %v\nwant: %v", got, task)
	}
}

func TestGetTasks(t *testing.T) {
	tasks := []logic.Task{
		{
			Name:        "my task",
			Description: "ok ok",
			Status:      "to do",
			Project:     "Project #1",
			InsertDate:  "2025-10-11",
		},
		{
			Name:        "my second task",
			Description: "ok it's a second task",
			Status:      "to do",
			Project:     "Project #1",
			InsertDate:  "2025-10-11",
		},
	}

	for i := range tasks {
		err := db.AddTask(tasks[i])

		if err != nil {
			t.Errorf("AddTask %d: %v", i, err)
		}

		tasks[i].Id = i + 1
	}

	got := db.GetTasks("Project #1")

	if len(got) != 2 {
		t.Errorf("AddTasks, length: %d", len(got))
	}

	for i := range tasks {
		if got[i].Name != tasks[i].Name ||
			got[i].Description != tasks[i].Description ||
			got[i].Status != tasks[i].Status ||
			got[i].Project != tasks[i].Project ||
			got[i].InsertDate != tasks[i].InsertDate {
			t.Errorf("\ngot: %v\nwant: %v", got[i], tasks[i])
		}
	}

}
