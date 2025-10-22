package logic

import (
	"testing"
	// "time"
)

func TestNewTask(t *testing.T) {
	result := NewTask("my first task", "ok ok", "doing", "my-project")
	expectation := Task{
		Id:          0,
		Name:        "my first task",
		Description: "ok ok",
		Status:      "doing",
		Project:     "my-project",
		// InsertDate:  time.Now().Format(time.DateOnly),
	}

	// if result != expectation {
	// 	t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	// }

	if result.Id != expectation.Id ||
		result.Name != expectation.Name ||
		result.Description != expectation.Description ||
		result.Status != expectation.Status ||
		result.Project != expectation.Project {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}
