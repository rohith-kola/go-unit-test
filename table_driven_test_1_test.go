/*
Program to test how go reacts to t.Parallel() with subtests using "runtime" package
*/

package mock_test

import (
	"runtime"
	"testing"
	"time"
)

func TestMockFunc(t *testing.T) {
	table := []struct {
		name     string
		input    int
		expected int
	}{
		{
			name:     "test1",
			input:    1,
			expected: 2,
		},
		{
			name:     "test2",
			input:    2,
			expected: 4,
		},
		{
			name:     "test3",
			input:    3,
			expected: 6,
		},
	}

	t.Logf("Start of TestMockFunc. Goroutines: %d", runtime.NumGoroutine())

	// This marks TestMockFunc as able to run in parallel with other top-level tests.
	t.Parallel()

	// Iterate over the test cases
	for _, tt := range table {
		// Create a new variable `tc` to capture the range variable `tt`.
		tc := tt // Required to do parallel execution of tests
		t.Run(tc.name, func(t *testing.T) {
			// This marks the subtest as able to run in parallel with other subtests.
			t.Parallel()
			t.Logf("  Subtest %s started. Goroutines: %d", tc.name, runtime.NumGoroutine())
			time.Sleep(10 * time.Millisecond) // Sleep to ensure goroutines run concurrently
			got := MockFunc(tc.input)
			if got != tc.expected {
				t.Errorf("mockFunc(%d) = %d; want %d", tc.input, got, tc.expected)
			}
		})
	}
}
