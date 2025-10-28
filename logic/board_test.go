package logic

import (
	"reflect"
	"testing"
)

func TestSplitTasksByStatuses(t *testing.T) {
	board := Board{
		project: Project{Name: "project #1", Statuses: []string{"to do", "doing", "done"}},
		tasks: []Task{
			{Name: "task1", Status: "to do"},
			{Name: "task2", Status: "doing"},
			{Name: "task3", Status: "to do"},
		},
	}

	expectation := map[string][]Task{
		"to do": {{Name: "task1", Status: "to do"}, {Name: "task3", Status: "to do"}},
		"doing": {{Name: "task2", Status: "doing"}},
	}

	result := board.splitTasksByStatuses()

	if len(result) != len(expectation) {
		t.Errorf("\nGot: %v\nWant: %v", len(result), len(expectation))
	}

	if !reflect.DeepEqual(result, expectation) {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

}

func TestGetPreviousStatus(t *testing.T) {
	board := Board{
		project: Project{Name: "project #1", Statuses: []string{"to do", "doing", "done"}},
		tasks: []Task{
			{Id: 1, Name: "task1", Status: "to do"},
			{Id: 2, Name: "task2", Status: "doing"},
			{Id: 3, Name: "task3", Status: "to do"},
		},
	}

	result := board.GetPreviousStatus(board.tasks[0])
	expectation := "to do"

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.GetPreviousStatus(board.tasks[1])
	expectation = "to do"

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}

func TestGetNextStatus(t *testing.T) {
	board := Board{
		project: Project{Name: "project #1", Statuses: []string{"to do", "doing", "done"}},
		tasks: []Task{
			{Id: 1, Name: "task1", Status: "to do"},
			{Id: 2, Name: "task2", Status: "doing"},
			{Id: 3, Name: "task3", Status: "to do"},
			{Id: 4, Name: "task4", Status: "done"},
		},
	}

	result := board.GetNextStatus(board.tasks[0])
	expectation := "doing"

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.GetNextStatus(board.tasks[1])
	expectation = "done"

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.GetNextStatus(board.tasks[3])
	expectation = "done"

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}

/*
func TestChangeTaskToPreviousStatus(t *testing.T) {
	board := Board{
		project: Project{Name: "project #1", Statuses: []string{"to do", "doing", "done"}},
		tasks: []Task{
			{Id: 1, Name: "task1", Status: "to do"},
			{Id: 2, Name: "task2", Status: "doing"},
			{Id: 3, Name: "task3", Status: "to do"},
		},
	}

	taskToUpdate := Task{Id: 1, Name: "task1", Status: "to do"}

	result := board.ChangeTaskToPreviousStatus(taskToUpdate)
	expectation := Task{Id: 1, Name: "task1", Status: "to do"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	taskToUpdate = Task{Id: 2, Name: "task2", Status: "doing"}

	result = board.ChangeTaskToPreviousStatus(taskToUpdate)
	expectation = Task{Id: 2, Name: "task2", Status: "to do"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}

func TestChangeTaskToNextStatus(t *testing.T) {
	board := Board{
		project: Project{Name: "project #1", Statuses: []string{"to do", "doing", "done"}},
		tasks: []Task{
			{Id: 1, Name: "task1", Status: "to do"},
			{Id: 2, Name: "task2", Status: "doing"},
			{Id: 3, Name: "task3", Status: "to do"},
			{Id: 4, Name: "task4", Status: "done"},
		},
	}

	taskToUpdate := Task{
		Id: 1, Name: "task1", Status: "to do",
	}

	result := board.ChangeTaskToNextStatus(taskToUpdate)
	expectation := Task{Id: 1, Name: "task1", Status: "doing"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	taskToUpdate = Task{
		Id: 2, Name: "task2", Status: "doing",
	}

	result = board.ChangeTaskToNextStatus(taskToUpdate)
	expectation = Task{Id: 2, Name: "task2", Status: "done"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	taskToUpdate = Task{Id: 3, Name: "task3", Status: "to do"}

	result = board.ChangeTaskToNextStatus(taskToUpdate)
	expectation = Task{Id: 3, Name: "task3", Status: "doing"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	taskToUpdate = Task{Id: 4, Name: "task4", Status: "done"}

	result = board.ChangeTaskToNextStatus(taskToUpdate)
	expectation = Task{Id: 4, Name: "task4", Status: "done"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}
*/

func TestGetPossibleStatusForProject(t *testing.T) {
	board := Board{
		project: Project{
			Name:     "project1",
			Statuses: []string{"to do", "doing", "done"},
		},
	}

	result := board.GetPossibleStatusForProject()
	expectation := board.project.Statuses

	if !reflect.DeepEqual(result, expectation) {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}
