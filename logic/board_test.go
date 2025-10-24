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

	result := board.SplitTasksByStatuses()

	if len(result) != len(expectation) {
		t.Errorf("\nGot: %v\nWant: %v", len(result), len(expectation))
	}

	if !reflect.DeepEqual(result, expectation) {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

}

func TestChangeTaskToPreviousStatus(t *testing.T) {
	board := Board{
		project: Project{Name: "project #1", Statuses: []string{"to do", "doing", "done"}},
		tasks: []Task{
			{Name: "task1", Status: "to do"},
			{Name: "task2", Status: "doing"},
			{Name: "task3", Status: "to do"},
		},
	}

	result := board.ChangeTaskToPreviousStatus(0)
	expectation := Task{Name: "task1", Status: "to do"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.ChangeTaskToPreviousStatus(1)
	expectation = Task{Name: "task2", Status: "to do"}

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
			{Name: "task1", Status: "to do"},
			{Name: "task2", Status: "doing"},
			{Name: "task3", Status: "to do"},
			{Name: "task4", Status: "done"},
		},
	}

	result := board.ChangeTaskToNextStatus(0)
	expectation := Task{Name: "task1", Status: "doing"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.ChangeTaskToNextStatus(1)
	expectation = Task{Name: "task2", Status: "done"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.ChangeTaskToNextStatus(2)
	expectation = Task{Name: "task3", Status: "doing"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}

	result = board.ChangeTaskToNextStatus(3)
	expectation = Task{Name: "task4", Status: "done"}

	if result != expectation {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
	if result.Name != expectation.Name || result.Status != expectation.Status {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}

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
