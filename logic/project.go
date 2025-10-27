package logic

import (
	"time"
)

type StorageProject interface {
	AddProject(Project) error
	DeleteProject(string) error
	GetProjects() []Project
	GetProject(string) Project
	UpdateProject(Project, string) error
}

func isValid(input string, charLimit int) bool { return len(input) <= charLimit }

type Project struct {
	Id         int      `db:"id"`
	Name       string   `db:"name"`
	Statuses   []string `db:"possibleStatuses"`
	InsertDate string   `db:"insertDate"`
}

func NewProject(name string, statuses []string) Project {
	if !isValid(name, 200) {
		return Project{}
	}
	for i := range statuses {
		if !isValid(statuses[i], 50) {
			return Project{}
		}
	}

	return Project{
		Name:       name,
		Statuses:   statuses,
		InsertDate: time.Now().Format(time.DateOnly),
	}
}
