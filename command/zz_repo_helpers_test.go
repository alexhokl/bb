package command

import (
	"testing"
)

// repoRunExpectError runs fn, capturing its output, and fails the test if it
// does not return an error.
func repoRunExpectError(t *testing.T, name string, fn func() error) {
	t.Helper()
	if _, err := captureStdout(t, fn); err == nil {
		t.Errorf("%s error = nil, want error", name)
	}
}
