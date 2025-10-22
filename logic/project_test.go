package logic

import (
	"reflect"
	"testing"
)

func TestNewProject(t *testing.T) {
	result := NewProject("my-project", []string{"to do", "doing", "done"})
	expectation := Project{
		Name:     "my-project",
		Statuses: []string{"to do", "doing", "done"},
	}

	if result.Name != expectation.Name ||
		!reflect.DeepEqual(result.Statuses, expectation.Statuses) {
		t.Errorf("\nGot: %v\nWant: %v", result, expectation)
	}
}

func TestIsValid(t *testing.T) {
	testCases := []struct {
		text        string
		charLimit   int
		expectation bool
	}{
		{text: "my short string", charLimit: 20, expectation: true},
		{text: "my longer string going over character limit", charLimit: 25, expectation: false},
	}

	for i := range testCases {
		t.Run(testCases[i].text, func(t *testing.T) {
			result := isValid(testCases[i].text, testCases[i].charLimit)

			if result != testCases[i].expectation {
				t.Errorf("\nGot: %t\nWant: %t", result, testCases[i].expectation)
			}
		})
	}
}
