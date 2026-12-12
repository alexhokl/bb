package command

import (
	"net/http"
	"testing"
)

func TestRunUnapprove(t *testing.T) {
	restore(t, &idOpts)
	idOpts = idOptions{id: 7}
	newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	api := useFakeAPI(t)
	api.handleStatus("DELETE "+prPath+"/approve", http.StatusNoContent, "")

	out, err := prCaptureOutput(t, func() error { return runUnapprove(nil, nil) })
	if err != nil {
		t.Fatalf("runUnapprove() error = %v", err)
	}
	assertContains(t, out, "Un-approved pull request [7].")
	if got := api.lastRequestTo("DELETE " + prPath + "/approve").Auth; got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the saved token", got)
	}
}

func TestRunUnapproveErrors(t *testing.T) {
	tests := []struct {
		name   string
		id     int32
		noRepo bool
		setup  func(*fakeAPI)
	}{
		{name: "invalid ID", id: 0},
		{name: "not a git repository", id: 7, noRepo: true},
		{name: "API error", id: 7, setup: func(api *fakeAPI) { api.handleError("DELETE " + prPath + "/approve") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &idOpts)
			idOpts = idOptions{id: tt.id}
			if tt.noRepo {
				prNoRepo(t)
			} else {
				newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			}
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runUnapprove(nil, nil) }); err == nil {
				t.Error("runUnapprove() error = nil, want error")
			}
		})
	}
}
