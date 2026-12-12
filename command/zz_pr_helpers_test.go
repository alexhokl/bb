package command

import (
	"os"
	"path/filepath"
	"testing"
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

const prPath = "/2.0/repositories/ws/repo/pullrequests/7"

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
