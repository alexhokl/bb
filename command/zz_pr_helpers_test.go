package command

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/fatih/color"
)

// prFullJSON is a pull request from branch feature to main with the fields
// the print helpers need (author, update time and link).
const prFullJSON = `{"id":7,"title":"Add feature","state":"OPEN",
	"author":{"display_name":"Alex"},
	"updated_on":"2026-01-02T03:04:05Z",
	"summary":{"raw":"Current description"},
	"links":{"html":{"href":"https://bitbucket.org/ws/repo/pull-requests/7"}},
	"source":{"branch":{"name":"feature"}},
	"destination":{"branch":{"name":"main"}}}`

// prCaptureOutput returns what fn writes to os.Stdout, including the coloured
// output of fatih/color (which writes to color.Output rather than
// os.Stdout), and the error fn returns.
func prCaptureOutput(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	originalStdout, originalColor := os.Stdout, color.Output
	os.Stdout, color.Output = w, w
	defer func() { os.Stdout, color.Output = originalStdout, originalColor }()

	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	errFn := fn()
	_ = w.Close()
	return <-done, errFn
}

// prNewRepoWithRemote creates a working repository whose origin is a local
// bare repository at a path containing "bitbucket.org/ws/repo.git", so the
// commands resolve workspace "ws" and repository "repo" while fetch, pull
// and push work without network. Both have branch main and branch feature
// (one commit ahead of main, with message "ABC-1 add feature"), with
// upstreams set; main is checked out. It returns the working directory.
func prNewRepoWithRemote(t *testing.T) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "bitbucket.org", "ws", "repo.git")
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	runGit(t, bare, "init", "-q", "--bare", "-b", "main")

	dir := newGitRepo(t, bare)
	runGit(t, dir, "push", "-q", "-u", "origin", "main")
	runGit(t, dir, "checkout", "-q", "-b", "feature")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "ABC-1 add feature")
	runGit(t, dir, "push", "-q", "-u", "origin", "feature")
	runGit(t, dir, "checkout", "-q", "main")
	return dir
}

// prWriteFile writes content to name in a temporary directory and returns
// its path.
func prWriteFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

// prNoRepo makes an empty directory (not a git repository) the working
// directory for the duration of the test.
func prNoRepo(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

const prPath = "/2.0/repositories/ws/repo/pullrequests/7"

// prDecodeBody decodes the JSON body of a request received by the fake API.
func prDecodeBody(t *testing.T, r fakeRequest) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatalf("decode body of %s: %v (%q)", r.Key, err, r.Body)
	}
	return body
}

// prRaw returns body[field]["raw"].
func prRaw(body map[string]any, field string) any {
	m, _ := body[field].(map[string]any)
	return m["raw"]
}

// prWriteFileIn creates an untracked file in dir.
func prWriteFileIn(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}
