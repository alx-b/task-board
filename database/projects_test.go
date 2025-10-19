package database

import (
	"reflect"
	"testing"

	"github.com/alx-b/task-board/logic"
)

var db *DB = NewDB(true)

func TestAddProject(t *testing.T) {
	proj := logic.Project{
		Name:       "testing",
		Statuses:   []string{"to do", "doing", "done"},
		InsertDate: "2025-10-10",
	}

	err := db.AddProject(proj)

	if err != nil {
		t.Errorf("AddProject: %v", err)
	}

}

func TestGetProject(t *testing.T) {
	proj := logic.Project{
		Name:       "testing",
		Statuses:   []string{"to do", "doing", "done"},
		InsertDate: "2025-10-10",
	}
	got := db.GetProject("testing")

	if got.Name != proj.Name ||
		!reflect.DeepEqual(got.Statuses, proj.Statuses) ||
		got.InsertDate != proj.InsertDate {
		t.Errorf("\ngot: %v\nwant: %v", got, proj)
	}

}

func TestUpdateProject(t *testing.T) {
	oldName := "testing"
	proj := logic.Project{
		Name:       "new name",
		Statuses:   []string{"to do", "doing", "done"},
		InsertDate: "2025-10-10",
	}
	err := db.UpdateProject(proj, oldName)

	if err != nil {
		t.Errorf("UpdateProject: %v", err)
	}

}

func TestGetProjectAfterUpdate(t *testing.T) {
	proj := logic.Project{
		Name:       "new name",
		Statuses:   []string{"to do", "doing", "done"},
		InsertDate: "2025-10-10",
	}

	got := db.GetProject("new name")

	if got.Name != proj.Name ||
		!reflect.DeepEqual(got.Statuses, proj.Statuses) ||
		got.InsertDate != proj.InsertDate {
		t.Errorf("\ngot: %v\nwant: %v", got, proj)
	}
}

func TestDeleteProject(t *testing.T) {
	err := db.DeleteProject("new name")

	if err != nil {
		t.Errorf("DeleteProject: %v", err)
	}
}

func TestGetProjectAfterDelete(t *testing.T) {
	proj := logic.Project{}

	got := db.GetProject("new name")

	if got.Name != proj.Name ||
		!reflect.DeepEqual(got.Statuses, proj.Statuses) ||
		got.InsertDate != proj.InsertDate {
		t.Errorf("\ngot: %v\nwant: %v", got, proj)
	}
}

func TestGetProjects(t *testing.T) {
	projs := []logic.Project{
		{
			Name:       "testing",
			Statuses:   []string{"to do", "doing", "done"},
			InsertDate: "2025-10-10",
		},
		{
			Name:       "testing2",
			Statuses:   []string{"to do", "doing", "review", "done"},
			InsertDate: "2025-10-10",
		},
	}

	err := db.AddProject(projs[0])

	if err != nil {
		t.Errorf("AddProject: %v", err)
	}

	err = db.AddProject(projs[1])

	if err != nil {
		t.Errorf("AddProject: %v", err)
	}

	got := db.GetProjects()

	if len(got) != 2 {
		t.Errorf("AddProject2, length: %d", len(got))
	}

	for i := range projs {
		if got[i].Name != projs[i].Name ||
			!reflect.DeepEqual(got[i].Statuses, projs[i].Statuses) ||
			got[i].InsertDate != projs[i].InsertDate {
			t.Errorf("\ngot: %v\nwant: %v", got, projs[i])
		}
	}
}
