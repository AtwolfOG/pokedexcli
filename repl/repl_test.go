package repl

import (
    "testing"
    "reflect"
    "fmt"
)

func TestCleanInput(t *testing.T){
cases := []struct {
	input    string
	expected []string
}{
	{
		input:    "  hello  world  ",
		expected: []string{"hello", "world"},
	},
	{
		input:    "  hello  ",
		expected: []string{"hello"},
	},
	{
		input:    "  Hello      wORLd  ",
		expected: []string{"hello", "world"},
	},
	// add more cases here
}
for _, c := range cases {
    actual := CleanInput(c.input)
    fmt.Printf("actual: %v, length of actual: %d",actual, len(actual))
    if len(actual) != len(c.expected){
        t.Errorf("expected length: %d, actual length: %d", len(c.expected), len(actual))
    }
	// Check the length of the actual slice against the expected slice
	// if they don't match, use t.Errorf to print an error message
	// and fail the test
	for i := range actual {
		word := actual[i]
		expectedWord := c.expected[i]
        if !reflect.DeepEqual(word, expectedWord){
            t.Fatalf("expected: %s, but got: %s", expectedWord, word)
        }
		// Check each word in the slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
	}
}
}
