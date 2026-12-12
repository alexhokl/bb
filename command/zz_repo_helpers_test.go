package command

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/fatih/color"
)

// repoDecodeBody decodes the JSON object body of a request received by the
// fake API.
func repoDecodeBody(t *testing.T, r fakeRequest) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatalf("request body %q is not a JSON object: %v", r.Body, err)
	}
	return body
}

// repoRunExpectError runs fn, capturing its output, and fails the test if it
// does not return an error.
func repoRunExpectError(t *testing.T, name string, fn func() error) {
	t.Helper()
	if _, err := captureStdout(t, fn); err == nil {
		t.Errorf("%s error = nil, want error", name)
	}
}

// repoCaptureStdout is captureStdout that also captures what fn writes with
// github.com/fatih/color, which otherwise keeps writing to the os.Stdout of
// when the program started.
func repoCaptureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	return captureStdout(t, func() error {
		original := color.Output
		color.Output = os.Stdout
		defer func() { color.Output = original }()
		return fn()
	})
}

// repoNoGitRepo makes an empty directory (no git repository) the working
// directory for the duration of the test.
func repoNoGitRepo(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}
