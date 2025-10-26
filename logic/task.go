package logic

import (
	"time"
)

type StorageTask interface {
	AddTask(Task) error
	DeleteTask(int) error
	DeleteTasksFromProject(string) error
	GetTasks(string) []Task
	GetTask(int) Task
	UpdateTask(Task) error
}

type Task struct {
	Id          int    `db:"id"`
	Name        string `db:"name"`
	Description string `db:"description"`
	Status      string `db:"status"`
	Project     string `db:"project"`
	InsertDate  string `db:"insertDate"`
}

func NewTask(name, description, status, project string) Task {
	if !isValid(name, 100) {
		return Task{}
	}
	if !isValid(description, 10000) {
		return Task{}
	}
	return Task{
		Name:        name,
		Description: description,
		Status:      status,
		Project:     project,
		InsertDate:  time.Now().Format(time.DateOnly),
	}
}
