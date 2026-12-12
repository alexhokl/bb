package command

import (
	"testing"
)

// prJSON is a pull request from branch feature to main.
const prJSON = `{"id":7,"title":"Add feature","state":"OPEN",
	"source":{"branch":{"name":"feature"}},
	"destination":{"branch":{"name":"main"}}}`

func TestRunApprove(t *testing.T) {
	restore(t, &approveOpts)
	restore(t, &idOpts)
	approveOpts = approveOptions{idOptions: idOptions{id: 7}}
	dir := newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	runGit(t, dir, "checkout", "-q", "-b", "feature")

	api := useFakeAPI(t)
	api.handleJSON("GET /2.0/repositories/ws/repo/pullrequests/7", prJSON)
	api.handleJSON("POST /2.0/repositories/ws/repo/pullrequests/7/approve", `{"approved":true}`)

	out, err := captureStdout(t, func() error { return runApprove(nil, nil) })
	if err != nil {
		t.Fatalf("runApprove() error = %v", err)
	}
	assertContains(t, out, "Approved pull request [7].", "Checked out to branch main.", "Deleted branch feature.")
	if got := api.lastRequestTo("POST /2.0/repositories/ws/repo/pullrequests/7/approve").Auth; got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the saved token", got)
	}
	if branch := runGit(t, dir, "branch", "--show-current"); branch != "main" {
		t.Errorf("current branch = %q, want main", branch)
	}
	if branches := runGit(t, dir, "branch", "--list", "feature"); branches != "" {
		t.Errorf("branch feature still exists")
	}
}

func TestRunApproveKeepBranch(t *testing.T) {
	restore(t, &approveOpts)
	approveOpts = approveOptions{idOptions: idOptions{id: 7}, isKeepBranch: true}
	dir := newGitRepo(t, "https://bitbucket.org/ws/repo.git")
	runGit(t, dir, "checkout", "-q", "-b", "feature")

	api := useFakeAPI(t)
	api.handleJSON("GET /2.0/repositories/ws/repo/pullrequests/7", prJSON)
	api.handleJSON("POST /2.0/repositories/ws/repo/pullrequests/7/approve", `{"approved":true}`)

	if _, err := captureStdout(t, func() error { return runApprove(nil, nil) }); err != nil {
		t.Fatalf("runApprove() error = %v", err)
	}
	if branch := runGit(t, dir, "branch", "--show-current"); branch != "feature" {
		t.Errorf("current branch = %q, want feature to be kept", branch)
	}
}

func TestRunApproveErrors(t *testing.T) {
	tests := []struct {
		name  string
		id    int32
		setup func(*fakeAPI)
	}{
		{name: "invalid ID", id: 0},
		{name: "pull request not found", id: 7, setup: func(api *fakeAPI) {
			api.handleStatus("GET /2.0/repositories/ws/repo/pullrequests/7", 404, `{"type":"error"}`)
		}},
		{name: "approval fails", id: 7, setup: func(api *fakeAPI) {
			api.handleJSON("GET /2.0/repositories/ws/repo/pullrequests/7", prJSON)
			api.handleError("POST /2.0/repositories/ws/repo/pullrequests/7/approve")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &approveOpts)
			approveOpts = approveOptions{idOptions: idOptions{id: tt.id}, isKeepBranch: true}
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := captureStdout(t, func() error { return runApprove(nil, nil) }); err == nil {
				t.Error("runApprove() error = nil, want error")
			}
		})
	}
}
